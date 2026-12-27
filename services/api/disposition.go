package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func dispositionTools(r chi.Router) {
	r.Get("/estates/{id}/dispositions", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !roleFor(r, id, []string{"admin", "operator", "owner"}) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(d)||jsonb_build_object('number',l.number,'title',l.title,'documents',coalesce((SELECT jsonb_agg(jsonb_build_object('id',f.id,'filename',f.filename)) FROM estate_documents f WHERE f.disposition_id=d.id),'[]'::jsonb)) ORDER BY l.number),'[]')
   FROM disposition_records d JOIN lots l ON l.id=d.lot_id WHERE l.estate_id=$1`, id)
	})
	r.Post("/estates/{id}/dispositions", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		var in struct {
			Lots                     []string
			Method, Recipient, Notes string
			OfferAmount              *int64
		}
		if !decode(w, r, &in) {
			return
		}
		switch in.Method {
		case "donation", "buyout", "secondary auction", "retention", "recycling", "disposal":
		default:
			fail(w, 400)
			return
		}
		if len(in.Lots) == 0 || len(in.Lots) > 1000 || (in.OfferAmount != nil && *in.OfferAmount < 0) {
			fail(w, 400)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		tag, e := tx.Exec(r.Context(), "UPDATE lots SET disposition=$3 WHERE estate_id=$1 AND id::text=ANY($2) AND state='UNSOLD' AND disposition=''", id, in.Lots, in.Method)
		if e != nil || tag.RowsAffected() != int64(len(in.Lots)) {
			fail(w, 409)
			return
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO disposition_records(lot_id,method,notes,recorded_by,recipient,offer_amount)
   SELECT id,$3,$4,$5,$6,$7 FROM lots WHERE estate_id=$1 AND id::text=ANY($2)`, id, in.Lots, in.Method, in.Notes, uid(r), in.Recipient, in.OfferAmount)
		if e == nil {
			_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,'inventory disposition routed')", id, uid(r))
		}
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Post("/estates/{id}/dispositions/{record}/complete", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		tag, e := tx.Exec(r.Context(), `UPDATE disposition_records d SET completed_at=now() FROM lots l WHERE l.id=d.lot_id AND l.estate_id=$1 AND d.id=$2 AND d.completed_at IS NULL`, id, chi.URLParam(r, "record"))
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409)
			return
		}
		_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,'disposition completed')", id, uid(r))
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
}
