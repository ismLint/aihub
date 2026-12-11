package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/ismlint/aihub/backend/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	direction := flag.String("direction", "up", "migration direction: up or down")
	directory := flag.String("dir", "migrations", "migration directory")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		fail(fmt.Errorf("open database: %w", err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fail(fmt.Errorf("ping database: %w", err))
	}
	if err := goose.SetDialect("postgres"); err != nil {
		fail(err)
	}

	switch *direction {
	case "up":
		err = goose.Up(db, *directory)
	case "down":
		err = goose.Down(db, *directory)
	default:
		fail(fmt.Errorf("direction must be up or down"))
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("migration failed", "error", err)
	os.Exit(1)
}
