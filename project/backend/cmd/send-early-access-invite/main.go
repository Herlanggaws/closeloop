package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/closeloop/api/internal/application"
	"github.com/closeloop/api/internal/config"
	"github.com/closeloop/api/internal/infrastructure/db"
	"github.com/closeloop/api/internal/infrastructure/email"
	"github.com/joho/godotenv"
)

func main() {
	send := flag.Bool("send", false, "actually send emails (default is dry-run)")
	limit := flag.Int("limit", 50, "max pending waitlist entries to process (oldest first)")
	flag.Parse()

	_ = godotenv.Load()
	_ = godotenv.Load(".env")
	_ = godotenv.Load(filepath.Join("..", ".env"))

	cfg := config.Load()
	sqlDB, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	migrations := filepath.Join("db", "migrations")
	if _, err := os.Stat(migrations); err != nil {
		migrations = filepath.Join("backend", "db", "migrations")
	}
	if err := db.Migrate(sqlDB, migrations); err != nil {
		log.Fatal(err)
	}

	store := &application.Store{DB: sqlDB}
	mailer := email.New(cfg.EmailFrom, cfg.ResendKey, cfg.StorageRoot)
	inviter := application.EarlyAccessInviter{
		Store:  store,
		Mail:   mailer,
		WebURL: cfg.WebURL,
		Send:   *send,
		Limit:  *limit,
		Printf: func(format string, args ...any) { fmt.Printf(format, args...) },
	}
	result, err := inviter.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	if *send {
		log.Printf("early-access invites: pending=%d sent=%d", result.Pending, result.Sent)
	}
}
