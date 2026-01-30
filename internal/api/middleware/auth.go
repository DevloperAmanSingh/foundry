package middleware

import (
	"strings"

	"foundry/internal/config"
	"foundry/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

func RequireAuth(db *gorm.DB, cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := extractToken(c)
		if token == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing token")
		}

		parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !parsed.Valid {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
		}

		claims, ok := parsed.Claims.(jwt.MapClaims)
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid claims")
		}

		sub, ok := claims["sub"].(string)
		if !ok || sub == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid subject")
		}

		var user models.User
		if err := db.First(&user, "id = ?", sub).Error; err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "user not found")
		}

		c.Locals("user", fiber.Map{
			"id":            user.ID.String(),
			"email":         user.Email,
			"github_id":     user.GithubID,
			"github_login":  user.GithubLogin,
			"github_avatar": user.GithubAvatar,
		})

		return c.Next()
	}
}

func extractToken(c *fiber.Ctx) string {
	auth := c.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}

	if token := c.Cookies("foundry_token"); token != "" {
		return token
	}

	return ""
}
