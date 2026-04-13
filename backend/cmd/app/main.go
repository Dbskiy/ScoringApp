package main

import (
	"ScoringApp/internal/db"
	"flag"
	"log"

	"ScoringApp/config"
	"ScoringApp/internal/app"
)

func main() {
	configPath := flag.String("config", "config/local.yaml", "path to yaml config file")
	flag.Parse()

	cfg := config.MustLoad(*configPath)

	err := db.RunMigrations(cfg)
	if err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}

	log.Printf("starting application: name=%s env=%s", cfg.App.Name, cfg.App.Env)

	if err := application.Run(); err != nil {
		log.Fatalf("application stopped with error: %v", err)
	}
}
