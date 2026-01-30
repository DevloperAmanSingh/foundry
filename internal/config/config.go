package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	DatabaseURL        string
	RedisURL           string
	DockerHost         string
	TraefikConfigPath  string
	BaseDomain         string
	GitHubClientID     string
	GitHubClientSecret string
	GitHubRedirectURL  string
	JWTSecret          string
	CookieSecure       bool
	CookieDomain       string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:               getEnv("PORT", "8000"),
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://foundry:foundry@localhost:5432/foundry?sslmode=disable"),
		RedisURL:           getEnv("REDIS_URL", "redis://localhost:6379"),
		DockerHost:         getEnv("DOCKER_HOST", "unix:///var/run/docker.sock"),
		TraefikConfigPath:  getEnv("TRAEFIK_CONFIG_PATH", "./docker/traefik/dynamic"),
		BaseDomain:         getEnv("BASE_DOMAIN", "foundry.local"),
		GitHubClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		GitHubRedirectURL:  getEnv("GITHUB_REDIRECT_URL", ""),
		JWTSecret:          getEnv("JWT_SECRET", ""),
		CookieSecure:       parseBool(getEnv("COOKIE_SECURE", "false")),
		CookieDomain:       getEnv("COOKIE_DOMAIN", ""),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func parseBool(val string) bool {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}
