package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func notifications(r chi.Router) {
	r.Get("/account/notifications", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		query(w, r, `SELECT jsonb_build_object('items',coalesce((SELECT jsonb_agg(to_jsonb(x)) FROM (SELECT * FROM notifications WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100)x),'[]'),'emailEnabled',coalesce((SELECT email_enabled FROM notification_preferences WHERE user_id=$1),true))`, uid(r))
	})
	r.Post("/account/notifications/settings", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		var in struct{ EmailEnabled bool }
		if !decode(w, r, &in) {
			return
		}
		_, e := db.Exec(r.Context(), "INSERT INTO notification_preferences(user_id,email_enabled) VALUES($1,$2) ON CONFLICT(user_id) DO UPDATE SET email_enabled=EXCLUDED.email_enabled", uid(r), in.EmailEnabled)
		if e != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Post("/account/notifications/{id}/read", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		_, e := db.Exec(r.Context(), "UPDATE notifications SET read_at=coalesce(read_at,now()) WHERE id=$1 AND user_id=$2", chi.URLParam(r, "id"), uid(r))
		if e != nil {
			fail(w, 400)
			return
		}
		respond(w, true)
	})
}

func bidderManagement(r chi.Router) {
	r.Get("/estates/{id}/bidders", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY x.paddle),'[]') FROM (SELECT b.user_id,b.paddle,b.approved,u.email FROM bidder_registrations b JOIN users u ON u.id=b.user_id WHERE b.estate_id=$1)x`, id)
	})
	r.Post("/estates/{id}/bidders/approval", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		var in struct {
			User     string
			Approved bool
		}
		if !decode(w, r, &in) {
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		tag, e := tx.Exec(r.Context(), "UPDATE bidder_registrations SET approved=$3 WHERE estate_id=$1 AND user_id=$2", id, in.User, in.Approved)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 404)
			return
		}
		_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,$3)", id, uid(r), "bidder approval changed: "+in.User)
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
}

func registrations(r chi.Router) {
	r.Get("/account/registrations", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		query(w, r, "SELECT coalesce(jsonb_agg(jsonb_build_object('estate',estate_id,'approved',approved)),'[]') FROM bidder_registrations WHERE user_id=$1", uid(r))
	})
}
