package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"skillsprint_back/internal/database"
	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/router"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	migrateOnly := flag.Bool("migrate-only", false, "Apply schema migrations and exit")
	seedDemo := flag.Bool("seed-demo", false, "Insert demo questions (idempotent)")
	createUser := flag.String("create-user", "", "Provision a user using SKILLSPRINT_BOOTSTRAP_TOKEN, then exit")
	admin := flag.Bool("admin", false, "Grant administrator privileges to a newly provisioned user")
	flag.Parse()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is required; see README.md")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("database configuration is invalid")
	}
	defer db.Close()
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		return fmt.Errorf("cannot connect to PostgreSQL; check DATABASE_URL")
	}
	if err = database.Migrate(ctx, db); err != nil {
		return err
	}
	if *seedDemo {
		if err = database.SeedDemo(ctx, db); err != nil {
			return err
		}
	}
	if *createUser != "" {
		token := os.Getenv("SKILLSPRINT_BOOTSTRAP_TOKEN")
		if len(token) < 32 {
			return fmt.Errorf("SKILLSPRINT_BOOTSTRAP_TOKEN must contain at least 32 characters")
		}
		id, err := (repository.Store{DB: db}).ProvisionUser(ctx, *createUser, token, *admin)
		if err != nil {
			return err
		}
		log.Printf("User provisioned: id=%d", id)
		return nil
	}
	if *migrateOnly {
		return nil
	}
	cfg := router.Config{DefaultInterviewMode: os.Getenv("INTERVIEW_MODE")}
	if cfg.DefaultInterviewMode != "" && cfg.DefaultInterviewMode != "demo" && cfg.DefaultInterviewMode != "gigachat" {
		return fmt.Errorf("INTERVIEW_MODE must be demo or gigachat")
	}
	if raw := os.Getenv("DEV_USER_ID"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return fmt.Errorf("invalid DEV_USER_ID")
		}
		if _, err = (repository.Store{DB: db}).User(ctx, id, ""); err != nil {
			return fmt.Errorf("DEV_USER_ID does not identify an existing user")
		}
		cfg.DevelopmentUserID = id
		log.Printf("Development authentication enabled for user %d; bind to localhost", id)
	}
	if os.Getenv("GIGACHAT_CREDENTIALS") != "" {
		cfg.GigaChat, err = interview.NewGigaChat(interview.GigaChatConfig{Credentials: os.Getenv("GIGACHAT_CREDENTIALS"), Scope: os.Getenv("GIGACHAT_SCOPE"), Model: os.Getenv("GIGACHAT_MODEL"), BaseURL: os.Getenv("GIGACHAT_BASE_URL"), OAuthURL: os.Getenv("GIGACHAT_OAUTH_URL"), CAFile: os.Getenv("GIGACHAT_CA_FILE")})
		if err != nil {
			return err
		}
	}
	if cfg.DefaultInterviewMode == "gigachat" && cfg.GigaChat == nil {
		return fmt.Errorf("GIGACHAT_CREDENTIALS is required for INTERVIEW_MODE=gigachat")
	}
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, origin)
		}
	}
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	engine.SetTrustedProxies(nil)
	router.RoutesWithConfig(engine, db, cfg)
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{Addr: addr, Handler: engine, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 65 * time.Second, IdleTimeout: 60 * time.Second}
	stop, stopCancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopCancel()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	log.Printf("SkillSprint listening on %s; Swagger: /swagger/index.html", addr)
	select {
	case err = <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-stop.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		return server.Shutdown(shutdownCtx)
	}
}
