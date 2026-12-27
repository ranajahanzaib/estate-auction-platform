package main

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"
)

func estateDocuments(r chi.Router) {
	r.Post("/estates/{id}/dispositions/{record}/documents", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
		if r.ParseMultipartForm(6<<20) != nil {
			fail(w, 400)
			return
		}
		f, h, e := r.FormFile("document")
		if e != nil {
			fail(w, 400)
			return
		}
		defer f.Close()
		content, e := io.ReadAll(io.LimitReader(f, (5<<20)+1))
		if e != nil || len(content) > 5<<20 || !bytes.HasPrefix(content, []byte("%PDF-")) {
			fail(w, 400)
			return
		}
		name := filepath.Base(h.Filename)
		if len(name) > 200 {
			fail(w, 400)
			return
		}
		tag, e := db.Exec(r.Context(), `INSERT INTO estate_documents(estate_id,disposition_id,filename,content,uploaded_by)
   SELECT $1,d.id,$3,$4,$5 FROM disposition_records d JOIN lots l ON l.id=d.lot_id WHERE d.id=$2 AND l.estate_id=$1`, id, chi.URLParam(r, "record"), name, content, uid(r))
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 404)
			return
		}
		respond(w, true)
	})
	r.Get("/estates/{id}/documents/{document}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !roleFor(r, id, []string{"admin", "operator", "owner"}) {
			fail(w, 403)
			return
		}
		var name string
		var content []byte
		if db.QueryRow(r.Context(), "SELECT filename,content FROM estate_documents WHERE estate_id=$1 AND id=$2", id, chi.URLParam(r, "document")).Scan(&name, &content) != nil {
			fail(w, 404)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
		w.Header().Set("Cache-Control", "no-store")
		w.Write(content)
	})
}
