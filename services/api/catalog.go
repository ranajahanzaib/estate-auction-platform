package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func catalog(r chi.Router) {
	r.Get("/estates/{id}/catalog", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		q := r.URL.Query()
		limit, _ := strconv.Atoi(q.Get("limit"))
		if limit < 1 || limit > 200 {
			limit = 50
		}
		offset, _ := strconv.Atoi(q.Get("offset"))
		if offset < 0 {
			offset = 0
		}
		order := "l.number"
		aggregateOrder := "x.number"
		switch q.Get("sort") {
		case "title":
			order = "l.title,l.number"
			aggregateOrder = "x.title,x.number"
		case "price":
			order = "l.price,l.number"
			aggregateOrder = "x.price,x.number"
		}
		min, _ := strconv.ParseInt(q.Get("min"), 10, 64)
		max, _ := strconv.ParseInt(q.Get("max"), 10, 64)
		query(w, r, `SELECT jsonb_build_object('items',coalesce(jsonb_agg(to_jsonb(x) ORDER BY `+aggregateOrder+`),'[]'),'total',coalesce(max(x.total),0)) FROM (
 SELECT l.id,l.number,l.title,l.description,l.category,l.condition,l.image,l.opening,l.increment,l.price,l.state,l.deadline,coalesce(r.name,'Unassigned') AS room,count(*) OVER() AS total
 FROM lots l JOIN estates e ON e.id=l.estate_id LEFT JOIN estate_rooms r ON r.id=l.room_id
 WHERE (e.id::text=$1 OR e.slug=$1) AND (e.state NOT IN ('Draft','Cataloging') OR e.organization_id IN (SELECT organization_id FROM organization_members WHERE user_id::text=$2))
 AND ($3='' OR to_tsvector('simple',l.title||' '||l.description||' '||l.category||' '||coalesce(r.name,'')||' '||e.title||' '||l.number::text) @@ plainto_tsquery('simple',$3))
 AND ($4='' OR r.name=$4) AND ($5='' OR l.category=$5) AND ($6='' OR l.state=$6) AND ($7::bigint=0 OR greatest(l.price,l.opening)>=$7) AND ($8::bigint=0 OR greatest(l.price,l.opening)<=$8) AND ($9='' OR l.condition ILIKE '%'||$9||'%')
 ORDER BY `+order+` LIMIT $10 OFFSET $11) x`, id, uid(r), q.Get("q"), q.Get("room"), q.Get("category"), q.Get("state"), min, max, q.Get("condition"), limit, offset)
	})
	r.Get("/lots/{id}/edit-data", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var estate string
		if db.QueryRow(r.Context(), "SELECT estate_id::text FROM lots WHERE id=$1", id).Scan(&estate) != nil || !catalogAccess(r, estate) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT to_jsonb(l)||jsonb_build_object('images',coalesce((SELECT jsonb_agg(url ORDER BY position) FROM lot_images WHERE lot_id=l.id),'[]')) FROM lots l WHERE id=$1`, id)
	})
	r.Post("/lots/{id}/edit", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var estate string
		if db.QueryRow(r.Context(), "SELECT estate_id::text FROM lots WHERE id=$1", id).Scan(&estate) != nil || !catalogAccess(r, estate) {
			fail(w, 403)
			return
		}
		var in struct {
			Title, Description, Room, Category, Condition, Dimensions, Weight, Brand, Handling string
			Opening, Increment, Reserve, EstimateLow, EstimateHigh                             int64
			Quantity                                                                           int
			Disassembly                                                                        bool
			Images                                                                             []string
		}
		if !decode(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Title) == "" || in.Opening <= 0 || in.Increment <= 0 || in.Reserve < 0 || in.Quantity < 1 || len(in.Images) > 20 || in.EstimateLow < 0 || in.EstimateHigh < in.EstimateLow {
			fail(w, 400)
			return
		}
		for _, url := range in.Images {
			if !strings.HasPrefix(url, "/api/media/") && !strings.HasPrefix(url, "/") {
				fail(w, 400)
				return
			}
			if strings.HasPrefix(url, "//") || strings.Contains(url, "..") {
				fail(w, 400)
				return
			}
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var state string
		if tx.QueryRow(r.Context(), "SELECT l.state FROM lots l JOIN estates e ON e.id=l.estate_id WHERE l.id=$1 AND e.state IN ('Draft','Cataloging','Preview','Scheduled') FOR UPDATE OF l", id).Scan(&state) != nil || state != "DRAFT" {
			fail(w, 409)
			return
		}
		var room string
		e = tx.QueryRow(r.Context(), "INSERT INTO estate_rooms(estate_id,name) VALUES($1,$2) ON CONFLICT(estate_id,name) DO UPDATE SET name=EXCLUDED.name RETURNING id::text", estate, in.Room).Scan(&room)
		cover := ""
		if len(in.Images) > 0 {
			cover = in.Images[0]
		}
		if e == nil {
			_, e = tx.Exec(r.Context(), `UPDATE lots SET title=$2,description=$3,room_id=$4,category=$5,condition=$6,opening=$7,increment=$8,reserve=$9,estimate_low=$10,estimate_high=$11,quantity=$12,dimensions=$13,weight=$14,brand=$15,handling=$16,disassembly=$17,image=$18 WHERE id=$1`, id, in.Title, in.Description, room, in.Category, in.Condition, in.Opening, in.Increment, in.Reserve, in.EstimateLow, in.EstimateHigh, in.Quantity, in.Dimensions, in.Weight, in.Brand, in.Handling, in.Disassembly, cover)
		}
		if e == nil {
			_, e = tx.Exec(r.Context(), "DELETE FROM lot_images WHERE lot_id=$1", id)
		}
		for i, url := range in.Images {
			if e != nil {
				break
			}
			_, e = tx.Exec(r.Context(), "INSERT INTO lot_images(lot_id,url,position) VALUES($1,$2,$3)", id, url, i)
		}
		if e == nil {
			_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,$3)", estate, uid(r), "lot edited: "+id)
		}
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Post("/lots/{id}/watch", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		var in struct{ Watching bool }
		if !decode(w, r, &in) {
			return
		}
		id := chi.URLParam(r, "id")
		var visible bool
		db.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM lots l JOIN estates e ON e.id=l.estate_id WHERE l.id=$1 AND e.state NOT IN ('Draft','Cataloging'))", id).Scan(&visible)
		if !visible {
			fail(w, 404)
			return
		}
		var e error
		if in.Watching {
			_, e = db.Exec(r.Context(), "INSERT INTO watchlists(user_id,lot_id) VALUES($1,$2) ON CONFLICT DO NOTHING", uid(r), id)
		} else {
			_, e = db.Exec(r.Context(), "DELETE FROM watchlists WHERE user_id=$1 AND lot_id=$2", uid(r), id)
		}
		if e != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Get("/account/watchlist", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(jsonb_build_object('id',l.id,'title',l.title,'number',l.number,'image',l.image,'state',l.state,'slug',e.slug)),'[]') FROM watchlists w JOIN lots l ON l.id=w.lot_id JOIN estates e ON e.id=l.estate_id WHERE w.user_id=$1`, uid(r))
	})
}
