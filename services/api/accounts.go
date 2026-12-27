package main

import (
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func queueToken(tx pgx.Tx, r *http.Request, id, email, kind string) error {
	t := token()
	_, e := tx.Exec(r.Context(), `INSERT INTO account_tokens(token_hash,user_id,kind,expires_at) VALUES($1,$2,$3,now()+interval '1 hour')`, hash(t), id, kind)
	if e != nil {
		return e
	}
	link := os.Getenv("WEB_ORIGIN") + "/?verify=" + t + "&kind=" + kind
	_, e = tx.Exec(r.Context(), `INSERT INTO email_jobs(recipient,subject,body) VALUES($1,$2,$3)`, email, "LotNight account "+kind, link)
	return e
}
func accounts(r chi.Router) {
	r.Post("/auth/confirm", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Token, Password string }
		if !decode(w, r, &in) {
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var id, kind string
		e = tx.QueryRow(r.Context(), `DELETE FROM account_tokens WHERE token_hash=$1 AND expires_at>now() RETURNING user_id::text,kind`, hash(in.Token)).Scan(&id, &kind)
		if e != nil {
			fail(w, 400)
			return
		}
		if kind == "reset" {
			if len(in.Password) < 12 || len(in.Password) > 72 {
				fail(w, 400)
				return
			}
			h, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
			if e != nil {
				fail(w, 400)
				return
			}
			_, e = tx.Exec(r.Context(), "UPDATE users SET password_hash=$1 WHERE id=$2", string(h), id)
			if e == nil {
				_, e = tx.Exec(r.Context(), "DELETE FROM sessions WHERE user_id=$1", id)
			}
			if e != nil {
				fail(w, 500)
				return
			}
		} else if kind == "verify" {
			_, e = tx.Exec(r.Context(), "UPDATE users SET verified=true WHERE id=$1", id)
			if e != nil {
				fail(w, 500)
				return
			}
		} else {
			fail(w, 400)
			return
		}
		if tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Post("/auth/reset", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email string }
		if !decode(w, r, &in) {
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var id string
		email := strings.ToLower(strings.TrimSpace(in.Email))
		e = tx.QueryRow(r.Context(), "SELECT id::text FROM users WHERE email=$1 AND NOT suspended", email).Scan(&id)
		if e == nil {
			if queueToken(tx, r, id, email, "reset") != nil || tx.Commit(r.Context()) != nil {
				fail(w, 500)
				return
			}
		}
		respond(w, true)
	})
}
