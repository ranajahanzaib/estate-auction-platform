package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("INITIAL_ADMIN_EMAIL")))
	password := os.Getenv("INITIAL_ADMIN_PASSWORD")
	if email == "" || len(password) < 12 || len(password) > 72 {
		log.Fatal("set INITIAL_ADMIN_EMAIL and a 12–72 byte INITIAL_ADMIN_PASSWORD")
	}
	h, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if e != nil {
		log.Fatal(e)
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	tx, e := db.Begin(ctx)
	if e != nil {
		log.Fatal(e)
	}
	defer tx.Rollback(ctx)
	var id, org string
	if e = tx.QueryRow(ctx, "INSERT INTO users(email,password_hash,verified,instance_admin) VALUES($1,$2,true,true) RETURNING id::text", email, string(h)).Scan(&id); e != nil {
		log.Fatal("user already exists or insert failed: ", e)
	}
	if e = tx.QueryRow(ctx, "INSERT INTO organizations(name) VALUES($1) RETURNING id::text", "LotNight organization").Scan(&org); e != nil {
		log.Fatal(e)
	}
	if _, e = tx.Exec(ctx, "INSERT INTO organization_members VALUES($1,$2,'admin')", org, id); e != nil {
		log.Fatal(e)
	}
	if e = tx.Commit(ctx); e != nil {
		log.Fatal(e)
	}
	log.Print("administrator created")
}
