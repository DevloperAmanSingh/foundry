package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"foundry/internal/config"
	"foundry/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	if h.cfg.GitHubClientID == "" || h.cfg.GitHubRedirectURL == "" {
		return fiber.NewError(fiber.StatusInternalServerError, "github oauth not configured")
	}

	state, err := generateState()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "state generation failed")
	}

	setCookie(c, "oauth_state", state, h.cfg)

	q := url.Values{}
	q.Set("client_id", h.cfg.GitHubClientID)
	q.Set("redirect_uri", h.cfg.GitHubRedirectURL)
	q.Set("state", state)
	q.Set("scope", "read:user user:email")

	authorizeURL := "https://github.com/login/oauth/authorize?" + q.Encode()
	return c.Redirect(authorizeURL, fiber.StatusFound)
}

func (h *AuthHandler) Callback(c *fiber.Ctx) error {
	code := c.Query("code")
	state := c.Query("state")
	if code == "" || state == "" {
		return fiber.NewError(fiber.StatusBadRequest, "missing code or state")
	}

	cookieState := c.Cookies("oauth_state")
	if cookieState == "" || cookieState != state {
		return fiber.NewError(fiber.StatusBadRequest, "invalid state")
	}

	if h.cfg.GitHubClientID == "" || h.cfg.GitHubClientSecret == "" || h.cfg.GitHubRedirectURL == "" {
		return fiber.NewError(fiber.StatusInternalServerError, "github oauth not configured")
	}

	token, err := h.exchangeCode(code, state)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "token exchange failed")
	}

	ghUser, err := h.fetchGitHubUser(token)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "github user fetch failed")
	}

	email := ghUser.Email
	if email == "" {
		email, err = h.fetchPrimaryEmail(token)
		if err != nil {
			return fiber.NewError(fiber.StatusBadGateway, "github email fetch failed")
		}
	}
	if email == "" {
		return fiber.NewError(fiber.StatusBadRequest, "no email available from github")
	}

	user, err := h.upsertUser(ghUser, email, token)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "user upsert failed")
	}

	jwtToken, err := h.issueJWT(user)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "token issue failed")
	}

	setCookie(c, "foundry_token", jwtToken, h.cfg)
	clearCookie(c, "oauth_state", h.cfg)

	return c.JSON(fiber.Map{
		"token": jwtToken,
		"user":  toUserResponse(user),
	})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	user := c.Locals("user")
	if user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}
	return c.JSON(user)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	clearCookie(c, "foundry_token", h.cfg)
	clearCookie(c, "oauth_state", h.cfg)
	return c.JSON(fiber.Map{"status": "ok"})
}

type githubUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func (h *AuthHandler) exchangeCode(code, state string) (string, error) {
	data := url.Values{}
	data.Set("client_id", h.cfg.GitHubClientID)
	data.Set("client_secret", h.cfg.GitHubClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", h.cfg.GitHubRedirectURL)
	data.Set("state", state)

	req, err := http.NewRequest(http.MethodPost, "https://github.com/login/oauth/access_token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	addGitHubHeaders(req)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("github token status %d", resp.StatusCode)
	}

	var payload struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		Scope       string `json:"scope"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}
	if payload.AccessToken == "" {
		return "", errors.New("missing access token")
	}
	return payload.AccessToken, nil
}

func (h *AuthHandler) fetchGitHubUser(token string) (*githubUser, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	addGitHubHeaders(req)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github user status %d", resp.StatusCode)
	}

	var user githubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (h *AuthHandler) fetchPrimaryEmail(token string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", err
	}
	addGitHubHeaders(req)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("github email status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var emails []githubEmail
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", err
	}

	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, nil
		}
	}
	for _, e := range emails {
		if e.Verified {
			return e.Email, nil
		}
	}
	if len(emails) > 0 {
		return emails[0].Email, nil
	}
	return "", nil
}

func (h *AuthHandler) upsertUser(ghUser *githubUser, email, token string) (*models.User, error) {
	var user models.User
	err := h.db.Where("github_id = ?", ghUser.ID).First(&user).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		err = h.db.Where("email = ?", email).First(&user).Error
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}

			user = models.User{
				Email:        email,
				GithubID:     &ghUser.ID,
				GithubToken:  &token,
				GithubLogin:  &ghUser.Login,
				GithubAvatar: &ghUser.AvatarURL,
			}
			if err := h.db.Create(&user).Error; err != nil {
				return nil, err
			}
			return &user, nil
		}
	}

	user.Email = email
	user.GithubID = &ghUser.ID
	user.GithubToken = &token
	user.GithubLogin = &ghUser.Login
	user.GithubAvatar = &ghUser.AvatarURL

	if err := h.db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (h *AuthHandler) issueJWT(user *models.User) (string, error) {
	if h.cfg.JWTSecret == "" {
		return "", errors.New("jwt secret not configured")
	}

	claims := jwt.MapClaims{
		"sub": user.ID.String(),
		"email": user.Email,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(h.cfg.JWTSecret))
}

func toUserResponse(user *models.User) fiber.Map {
	return fiber.Map{
		"id":            user.ID.String(),
		"email":         user.Email,
		"github_id":     user.GithubID,
		"github_login":  user.GithubLogin,
		"github_avatar": user.GithubAvatar,
	}
}

func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func addGitHubHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "foundry")
}

func setCookie(c *fiber.Ctx, name, value string, cfg *config.Config) {
	cookie := new(fiber.Cookie)
	cookie.Name = name
	cookie.Value = value
	cookie.HTTPOnly = true
	cookie.Secure = cfg.CookieSecure
	cookie.SameSite = "Lax"
	cookie.Path = "/"
	if cfg.CookieDomain != "" {
		cookie.Domain = cfg.CookieDomain
	}
	cookie.Expires = time.Now().Add(24 * time.Hour)
	c.Cookie(cookie)
}

func clearCookie(c *fiber.Ctx, name string, cfg *config.Config) {
	cookie := new(fiber.Cookie)
	cookie.Name = name
	cookie.Value = ""
	cookie.HTTPOnly = true
	cookie.Secure = cfg.CookieSecure
	cookie.SameSite = "Lax"
	cookie.Path = "/"
	if cfg.CookieDomain != "" {
		cookie.Domain = cfg.CookieDomain
	}
	cookie.Expires = time.Now().Add(-1 * time.Hour)
	c.Cookie(cookie)
}
