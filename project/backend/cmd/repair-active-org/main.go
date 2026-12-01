package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"path/filepath"

	"github.com/closeloop/api/internal/application"
	"github.com/closeloop/api/internal/config"
	"github.com/closeloop/api/internal/infrastructure/db"
	"github.com/joho/godotenv"
)

func main() {
	apply := flag.Bool("apply", false, "restore lost personal orgs and clear stale active_org_id (default is dry-run)")
	flag.Parse()

	_ = godotenv.Load()
	_ = godotenv.Load(".env")
	_ = godotenv.Load(filepath.Join("..", ".env"))

	cfg := config.Load()
	host, dbname := application.DatabaseTarget(cfg.DatabaseURL)
	fmt.Printf("repair-active-org: database host=%s dbname=%s\n", host, dbname)

	sqlDB, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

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
		log.Printf("repair-active-org: restored_personal=%d cleared_stale=%d listed_no_membership=%d",
			result.RestoredPersonal, result.ClearedStaleActive, result.ListedNoMembership)
	}
}
