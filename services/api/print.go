package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	qrcode "github.com/skip2/go-qrcode"
)

func printing(r chi.Router) {
	r.Get("/lots/{id}/label-qr", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var estate string
		if db.QueryRow(r.Context(), "SELECT estate_id::text FROM lots WHERE id=$1", id).Scan(&estate) != nil || !catalogAccess(r, estate) {
			fail(w, 403)
			return
		}
		png, e := qrcode.Encode("lotnight:lot:"+id, qrcode.Medium, 256)
		if e != nil {
			fail(w, 500)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(png)
	})
	r.Get("/account/pickups/{id}/qr", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		var pass string
		if db.QueryRow(r.Context(), `SELECT b.pass FROM pickup_bookings b JOIN invoices i ON i.id=b.invoice_id WHERE b.id=$1 AND i.user_id=$2 AND i.status='paid'`, chi.URLParam(r, "id"), uid(r)).Scan(&pass) != nil {
			fail(w, 403)
			return
		}
		png, e := qrcode.Encode(pass, qrcode.Medium, 256)
		if e != nil {
			fail(w, 500)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "image/png")
		w.Write(png)
	})
}

func customerDocuments(r chi.Router) {
	r.Get("/account/invoices/{id}", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		query(w, r, `SELECT to_jsonb(i)||jsonb_build_object('estate_title',e.title,
   'items',coalesce((SELECT jsonb_agg(jsonb_build_object('number',l.number,'title',l.title,'amount',ii.amount) ORDER BY l.number) FROM invoice_items ii JOIN lots l ON l.id=ii.lot_id WHERE ii.invoice_id=i.id),'[]'),
   'payments',coalesce((SELECT jsonb_agg(jsonb_build_object('amount',p.amount,'created_at',p.created_at)) FROM payments p WHERE p.invoice_id=i.id),'[]'))
   FROM invoices i JOIN estates e ON e.id=i.estate_id WHERE i.id=$1 AND i.user_id=$2`, chi.URLParam(r, "id"), uid(r))
	})
	r.Get("/account/pickups/{id}", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		query(w, r, `SELECT to_jsonb(b)||jsonb_build_object('starts_at',p.starts_at,'estate_title',e.title,'address',e.address,'instructions',p.instructions,
   'items',coalesce((SELECT jsonb_agg(jsonb_build_object('number',l.number,'title',l.title) ORDER BY l.number) FROM invoice_items ii JOIN lots l ON l.id=ii.lot_id WHERE ii.invoice_id=i.id),'[]'))
   FROM pickup_bookings b JOIN invoices i ON i.id=b.invoice_id JOIN pickup_windows p ON p.id=b.window_id JOIN estates e ON e.id=i.estate_id
   WHERE b.id=$1 AND i.user_id=$2 AND i.status='paid'`, chi.URLParam(r, "id"), uid(r))
	})
}
