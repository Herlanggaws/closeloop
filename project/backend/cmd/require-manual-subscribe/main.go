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
	notify := flag.Bool("notify", false, "email owners and set a 7-day subscribe deadline")
	enforce := flag.Bool("enforce", false, "move overdue unpaid orgs to Free")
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
	runner := application.RequireManualSubscribe{
		Store:     store,
		Mail:      mailer,
		WebURL:    cfg.WebURL,
		ExemptIDs: application.ExemptSet(cfg.AdminExemptOrgIDs),
		Notify:    *notify,
		Enforce:   *enforce,
		Printf:    func(format string, args ...any) { fmt.Printf(format, args...) },
	}
	result, err := runner.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	if *notify || *enforce {
		log.Printf("require-manual-subscribe: listed=%d notified=%d skipped=%d enforced=%d",
			result.Listed, result.Notified, result.Skipped, result.Enforced)
	}
}
