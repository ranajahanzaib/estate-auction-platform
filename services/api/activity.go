package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func activity(r chi.Router) {
	r.Get("/lots/{id}/activity", func(w http.ResponseWriter, r *http.Request) {
		query(w, r, `SELECT jsonb_build_object('leading',coalesce(l.winner::text=$2,false),'events',coalesce((SELECT jsonb_agg(to_jsonb(x)) FROM (SELECT seq,payload->'price' AS price,created_at FROM outbox_events WHERE estate_id=l.estate_id AND kind='lot.updated' AND payload->>'lotId'=l.id::text ORDER BY seq DESC LIMIT 20)x),'[]'::jsonb)) FROM lots l JOIN estates e ON e.id=l.estate_id WHERE l.id=$1 AND e.state<>'Draft'`, chi.URLParam(r, "id"), uid(r))
	})
}
