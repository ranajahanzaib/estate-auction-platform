package main

import (
	"encoding/csv"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func catalogBulk(r chi.Router) {
	r.Get("/estates/{id}/catalog.csv", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !catalogAccess(r, id) {
			fail(w, 403)
			return
		}
		rows, e := db.Query(r.Context(), `SELECT l.number,l.title,l.description,coalesce(r.name,''),l.category,l.condition,l.opening,l.increment FROM lots l LEFT JOIN estate_rooms r ON r.id=l.room_id WHERE l.estate_id=$1 ORDER BY l.number`, id)
		if e != nil {
			fail(w, 500)
			return
		}
		defer rows.Close()
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=catalog.csv")
		out := csv.NewWriter(w)
		out.Write([]string{"number", "title", "description", "room", "category", "condition", "opening_minor", "increment_minor"})
		for rows.Next() {
			var n int
			var opening, increment int64
			var title, desc, room, category, condition string
			if rows.Scan(&n, &title, &desc, &room, &category, &condition, &opening, &increment) != nil {
				return
			}
			safe := func(s string) string {
				if strings.HasPrefix(s, "=") || strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "@") {
					return "'" + s
				}
				return s
			}
			out.Write([]string{strconv.Itoa(n), safe(title), safe(desc), safe(room), safe(category), safe(condition), strconv.FormatInt(opening, 10), strconv.FormatInt(increment, 10)})
		}
		out.Flush()
	})
	r.Post("/estates/{id}/catalog-import", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !catalogAccess(r, id) {
			fail(w, 403)
			return
		}
		var in struct{ CSV string }
		if !decode(w, r, &in) {
			return
		}
		reader := csv.NewReader(strings.NewReader(in.CSV))
		reader.FieldsPerRecord = 8
		header, e := reader.Read()
		if e != nil || strings.Join(header, ",") != "number,title,description,room,category,condition,opening_minor,increment_minor" {
			fail(w, 400)
			return
		}
		type row struct {
			title, desc, room, category, condition string
			opening, increment                     int64
		}
		var items []row
		for {
			record, e := reader.Read()
			if e == io.EOF {
				break
			}
			if e != nil || len(items) >= 1000 {
				fail(w, 400)
				return
			}
			a, e1 := strconv.ParseInt(record[6], 10, 64)
			b, e2 := strconv.ParseInt(record[7], 10, 64)
			if strings.TrimSpace(record[1]) == "" || strings.TrimSpace(record[3]) == "" || e1 != nil || e2 != nil || a <= 0 || b <= 0 || a > 100000000000 || b > 100000000000 {
				fail(w, 400)
				return
			}
			items = append(items, row{record[1], record[2], record[3], record[4], record[5], a, b})
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var state string
		if tx.QueryRow(r.Context(), "SELECT state FROM estates WHERE id=$1 FOR UPDATE", id).Scan(&state) != nil || (state != "Draft" && state != "Cataloging") {
			fail(w, 409)
			return
		}
		var n int
		if tx.QueryRow(r.Context(), "SELECT coalesce(max(number),0) FROM lots WHERE estate_id=$1", id).Scan(&n) != nil {
			fail(w, 500)
			return
		}
		for _, v := range items {
			var room string
			e = tx.QueryRow(r.Context(), "INSERT INTO estate_rooms(estate_id,name) VALUES($1,$2) ON CONFLICT(estate_id,name) DO UPDATE SET name=EXCLUDED.name RETURNING id::text", id, v.room).Scan(&room)
			if e != nil {
				fail(w, 500)
				return
			}
			n++
			_, e = tx.Exec(r.Context(), "INSERT INTO lots(estate_id,room_id,number,title,description,category,condition,opening,increment) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)", id, room, n, v.title, v.desc, v.category, v.condition, v.opening, v.increment)
			if e != nil {
				fail(w, 500)
				return
			}
		}
		_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,$3)", id, uid(r), "catalog imported")
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, map[string]int{"imported": len(items)})
	})
	r.Post("/estates/{id}/catalog-bulk", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !catalogAccess(r, id) {
			fail(w, 403)
			return
		}
		var in struct {
			Lots           []string
			Room, Category string
		}
		if !decode(w, r, &in) {
			return
		}
		if len(in.Lots) == 0 || len(in.Lots) > 1000 || (in.Room == "" && in.Category == "") {
			fail(w, 400)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var state string
		if tx.QueryRow(r.Context(), "SELECT state FROM estates WHERE id=$1 FOR UPDATE", id).Scan(&state) != nil || (state != "Draft" && state != "Cataloging" && state != "Preview") {
			fail(w, 409)
			return
		}
		var room *string
		if in.Room != "" {
			var v string
			e = tx.QueryRow(r.Context(), "INSERT INTO estate_rooms(estate_id,name) VALUES($1,$2) ON CONFLICT(estate_id,name) DO UPDATE SET name=EXCLUDED.name RETURNING id::text", id, in.Room).Scan(&v)
			if e != nil {
				fail(w, 400)
				return
			}
			room = &v
		}
		tag, e := tx.Exec(r.Context(), "UPDATE lots SET room_id=coalesce($3::uuid,room_id),category=coalesce(nullif($4,''),category) WHERE estate_id=$1 AND id::text=ANY($2) AND state='DRAFT'", id, in.Lots, room, in.Category)
		if e != nil || tag.RowsAffected() != int64(len(in.Lots)) {
			fail(w, 409)
			return
		}
		_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,'catalog bulk edit')", id, uid(r))
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
}
