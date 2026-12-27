package main

import (
	"lotnight/internal/engine"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

func demoBid(r chi.Router) {
	r.Post("/estates/{id}/demo-bid", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if os.Getenv("DEMO_MODE") != "true" || !operator(r, id) {
			fail(w, 403)
			return
		}
		var demo bool
		if db.QueryRow(r.Context(), "SELECT demo FROM estates WHERE id=$1", id).Scan(&demo) != nil || !demo {
			fail(w, 403)
			return
		}
		ctx := r.Context()
		pw, _ := bcrypt.GenerateFromPassword([]byte(token()), bcrypt.MinCost)
		var bot, lot string
		var price, opening, inc int64
		e := db.QueryRow(ctx, `INSERT INTO users(email,password_hash,verified) VALUES($1,$2,true) ON CONFLICT(email) DO UPDATE SET email=EXCLUDED.email RETURNING id::text`, "simulation-"+id+"@lotnight.invalid", string(pw)).Scan(&bot)
		if e != nil {
			fail(w, 500)
			return
		}
		_, e = db.Exec(ctx, `INSERT INTO bidder_registrations(estate_id,user_id,approved,paddle) SELECT $1,$2,true,coalesce(max(paddle),0)+1 FROM bidder_registrations WHERE estate_id=$1 ON CONFLICT DO NOTHING`, id, bot)
		if e != nil {
			fail(w, 500)
			return
		}
		e = db.QueryRow(ctx, `SELECT id::text,price,opening,increment FROM lots WHERE estate_id=$1 AND state IN ('OPEN','EXTENDED') LIMIT 1`, id).Scan(&lot, &price, &opening, &inc)
		if e != nil {
			fail(w, 409)
			return
		}
		max := opening
		if price > 0 {
			max = price + inc
		}
		if engine.Bid(ctx, db, lot, bot, token(), max) != nil {
			fail(w, 409)
			return
		}
		respond(w, true)
	})
}
