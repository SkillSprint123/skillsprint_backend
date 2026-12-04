// Package config reads process settings without opening databases or starting servers.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"

	"skillsprint_back/internal/interview"
)

type Config struct {
	DatabaseURL              string
	HTTPAddr                 string
	BootstrapToken           string
	DevelopmentUserID        int64
	DefaultInterviewMode     string
	AllowedOrigins           []string
	PartitionBrowserSessions bool
	GigaChat                 interview.GigaChatConfig
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Parser errors can include source lines containing credentials.
		return Config{}, fmt.Errorf("cannot load .env; check file permissions and syntax")
	}

	cfg := Config{
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		HTTPAddr:             os.Getenv("HTTP_ADDR"),
		BootstrapToken:       os.Getenv("SKILLSPRINT_BOOTSTRAP_TOKEN"),
		DefaultInterviewMode: os.Getenv("INTERVIEW_MODE"),
		GigaChat: interview.GigaChatConfig{
			CloudAPIKey: os.Getenv("CLOUDRU_API_KEY"),
			Credentials: os.Getenv("GIGACHAT_CREDENTIALS"),
			Scope:       os.Getenv("GIGACHAT_SCOPE"),
			Model:       os.Getenv("GIGACHAT_MODEL"),
			BaseURL:     os.Getenv("GIGACHAT_BASE_URL"),
			OAuthURL:    os.Getenv("GIGACHAT_OAUTH_URL"),
			CAFile:      os.Getenv("GIGACHAT_CA_FILE"),
		},
	}
	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL is required; see README.md")
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = "127.0.0.1:8080"
	}
	if cfg.DefaultInterviewMode != "" && cfg.DefaultInterviewMode != "demo" && cfg.DefaultInterviewMode != "gigachat" {
		return cfg, fmt.Errorf("INTERVIEW_MODE must be demo or gigachat")
	}
	if raw := os.Getenv("DEV_USER_ID"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return cfg, fmt.Errorf("invalid DEV_USER_ID")
		}
		cfg.DevelopmentUserID = id
	}
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, origin)
		}
	}
	if raw := os.Getenv("BROWSER_SESSION_PARTITIONED"); raw != "" {
		partitioned, err := strconv.ParseBool(raw)
		if err != nil {
			return cfg, fmt.Errorf("invalid BROWSER_SESSION_PARTITIONED: use true or false")
		}
		cfg.PartitionBrowserSessions = partitioned
	}
	return cfg, nil
}
