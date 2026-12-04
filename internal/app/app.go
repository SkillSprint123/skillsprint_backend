// Package app assembles dependencies and owns their lifetimes.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/config"
	"skillsprint_back/internal/database"
	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/repository/postgres"
	"skillsprint_back/internal/router"
)

func Run(ctx context.Context, cfg config.Config, options Options) error {
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database configuration is invalid")
	}
	defer db.Close()
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	startupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err = db.PingContext(startupCtx); err != nil {
		return fmt.Errorf("cannot connect to PostgreSQL; check DATABASE_URL")
	}
	if err = database.Migrate(startupCtx, db); err != nil {
		return err
	}
	if options.SeedDemo {
		if err = database.SeedDemo(startupCtx, db); err != nil {
			return err
		}
	}
	store := postgres.Store{DB: db}
	if options.BindEmail != "" {
		if cfg.BootstrapToken == "" {
			return fmt.Errorf("set SKILLSPRINT_BOOTSTRAP_TOKEN to the existing user's API token")
		}
		email, err := auth.NormalizeEmail(options.BindEmail)
		if err != nil {
			return err
		}
		hash, err := auth.HashPassword(options.AccountPassword)
		if err != nil {
			return fmt.Errorf("SKILLSPRINT_ACCOUNT_PASSWORD: %w", err)
		}
		id, err := store.BindAccountEmail(startupCtx, cfg.BootstrapToken, email, hash)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return fmt.Errorf("API token does not identify a user without an email")
		case errors.Is(err, repository.ErrConflict):
			return fmt.Errorf("email is already registered")
		case err != nil:
			return err
		}
		log.Printf("Email bound to user: id=%d", id)
		return nil
	}
	if options.CreateUser != "" {
		if len(cfg.BootstrapToken) < 32 {
			return fmt.Errorf("SKILLSPRINT_BOOTSTRAP_TOKEN must contain at least 32 characters")
		}
		id, err := store.ProvisionUser(startupCtx, options.CreateUser, cfg.BootstrapToken, options.Admin)
		if err != nil {
			return err
		}
		log.Printf("User provisioned: id=%d", id)
		return nil
	}
	if options.MigrateOnly {
		return nil
	}

	httpConfig := router.Config{
		DevelopmentUserID:        cfg.DevelopmentUserID,
		DefaultInterviewMode:     cfg.DefaultInterviewMode,
		AllowedOrigins:           cfg.AllowedOrigins,
		PartitionBrowserSessions: cfg.PartitionBrowserSessions,
	}
	if cfg.DevelopmentUserID != 0 {
		if _, err = store.User(startupCtx, cfg.DevelopmentUserID, ""); err != nil {
			return fmt.Errorf("DEV_USER_ID does not identify an existing user")
		}
		log.Printf("Development authentication enabled for user %d; bind to localhost", cfg.DevelopmentUserID)
	}
	if cfg.GigaChat.CloudAPIKey != "" || cfg.GigaChat.Credentials != "" {
		httpConfig.GigaChat, err = interview.NewGigaChat(cfg.GigaChat)
		if err != nil {
			return err
		}
	}
	if cfg.DefaultInterviewMode == "gigachat" && httpConfig.GigaChat == nil {
		return fmt.Errorf("CLOUDRU_API_KEY or GIGACHAT_CREDENTIALS is required for INTERVIEW_MODE=gigachat")
	}
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	engine.SetTrustedProxies(nil)
	router.RoutesWithConfig(engine, db, httpConfig)
	return serve(ctx, cfg.HTTPAddr, engine)
}
