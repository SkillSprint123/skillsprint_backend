package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"skillsprint_back/internal/app"
	"skillsprint_back/internal/config"
)

func main() {
	var options app.Options
	flag.BoolVar(&options.MigrateOnly, "migrate-only", false, "Apply schema migrations and exit")
	flag.BoolVar(&options.SeedDemo, "seed-demo", false, "Insert demo questions (idempotent)")
	flag.StringVar(&options.CreateUser, "create-user", "", "Provision a user using SKILLSPRINT_BOOTSTRAP_TOKEN, then exit")
	flag.BoolVar(&options.Admin, "admin", false, "Grant administrator privileges to a newly provisioned user")
	flag.StringVar(&options.BindEmail, "bind-email", "", "Bind email to an existing user identified by SKILLSPRINT_BOOTSTRAP_TOKEN, then exit")
	flag.Parse()
	if options.BindEmail != "" {
		if options.CreateUser != "" || options.Admin {
			log.Fatal("--bind-email cannot be combined with --create-user or --admin")
		}
		options.AccountPassword = os.Getenv("SKILLSPRINT_ACCOUNT_PASSWORD")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err = app.Run(ctx, cfg, options); err != nil {
		log.Fatal(err)
	}
}
