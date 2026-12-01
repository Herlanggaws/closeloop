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
	"github.com/joho/godotenv"
)

func main() {
	apply := flag.Bool("apply", false, "write active_org_id for orphan users (default is dry-run)")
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

	runner := application.RepairActiveOrg{
		Store:  &application.Store{DB: sqlDB},
		Apply:  *apply,
		Printf: func(format string, args ...any) { fmt.Printf(format, args...) },
	}
	result, err := runner.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	if *apply {
		log.Printf("repair-active-org: orphans=%d repaired=%d listed_no_membership=%d",
			result.Orphans, result.Repaired, result.ListedNoMembership)
	}
}
