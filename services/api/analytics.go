package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func analytics(r chi.Router) {
	r.Get("/estates/{id}/analytics", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !roleFor(r, id, []string{"admin", "operator", "owner"}) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY x.room),'[]') FROM (
 SELECT coalesce(r.name,'Unassigned') AS room,count(*) AS total,
 count(*) FILTER(WHERE l.state='SOLD') AS sold,
 count(*) FILTER(WHERE l.state='UNSOLD') AS unsold,
 coalesce(sum(l.price) FILTER(WHERE l.state='SOLD'),0) AS hammer
 FROM lots l LEFT JOIN estate_rooms r ON r.id=l.room_id WHERE l.estate_id=$1
 GROUP BY coalesce(r.name,'Unassigned')) x`, id)
	})
}
