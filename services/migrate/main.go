package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	db, e := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	files, e := filepath.Glob("database/migrations/*.sql")
	if len(files) == 0 {
		files, e = filepath.Glob("../database/migrations/*.sql")
	}
	if e != nil || len(files) == 0 {
		log.Fatal("migration files not found")
	}
	sort.Strings(files)
	tx, e := db.Begin(ctx)
	if e != nil {
		log.Fatal(e)
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(87134102)"); e != nil {
		log.Fatal(e)
	}
	if _, e = tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations(name text PRIMARY KEY,applied_at timestamptz NOT NULL DEFAULT now())"); e != nil {
		log.Fatal(e)
	}
	for _, f := range files {
		name := filepath.Base(f)
		var exists bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)", name).Scan(&exists); e != nil {
			log.Fatal(e)
		}
		if exists {
			continue
		}
		b, e := os.ReadFile(f)
		if e != nil {
			log.Fatal(e)
		}
		if _, e = tx.Exec(ctx, string(b)); e != nil {
			log.Fatal(e)
		}
		if _, e = tx.Exec(ctx, "INSERT INTO schema_migrations(name) VALUES($1)", name); e != nil {
			log.Fatal(e)
		}
		log.Print("applied ", name)
	}
	if e = tx.Commit(ctx); e != nil {
		log.Fatal(e)
	}
}
