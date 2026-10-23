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
	flag.Parse()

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
