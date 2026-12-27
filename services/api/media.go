package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func storage() (*minio.Client, string, error) {
	endpoint := os.Getenv("S3_ENDPOINT")
	bucket := os.Getenv("S3_BUCKET")
	c, e := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(os.Getenv("S3_ACCESS_KEY"), os.Getenv("S3_SECRET_KEY"), ""), Secure: os.Getenv("S3_TLS") == "true"})
	return c, bucket, e
}
func media(r chi.Router) {
	r.Post("/estates/{id}/media", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !catalogAccess(r, id) {
			fail(w, 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
		if r.ParseMultipartForm(12<<20) != nil {
			fail(w, 400)
			return
		}
		f, _, e := r.FormFile("image")
		if e != nil {
			fail(w, 400)
			return
		}
		defer f.Close()
		b, e := io.ReadAll(f)
		if e != nil {
			fail(w, 400)
			return
		}
		cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
		if e != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 24000000 {
			fail(w, 400)
			return
		}
		img, _, e := image.Decode(bytes.NewReader(b))
		if e != nil {
			fail(w, 400)
			return
		}
		var full, thumb bytes.Buffer
		if jpeg.Encode(&full, img, &jpeg.Options{Quality: 85}) != nil {
			fail(w, 400)
			return
		}
		width := 480
		if cfg.Width < width {
			width = cfg.Width
		}
		height := cfg.Height * width / cfg.Width
		if height < 1 {
			height = 1
		}
		small := image.NewRGBA(image.Rect(0, 0, width, height))
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				c := color.RGBAModel.Convert(img.At(x*cfg.Width/width, y*cfg.Height/height))
				small.Set(x, y, c)
			}
		}
		jpeg.Encode(&thumb, small, &jpeg.Options{Quality: 80})
		key := ""
		var content, thumbnail any = full.Bytes(), thumb.Bytes()
		if os.Getenv("S3_ENDPOINT") != "" {
			client, bucket, err := storage()
			if err != nil {
				fail(w, 503)
				return
			}
			key = token()
			_, err = client.PutObject(r.Context(), bucket, key, bytes.NewReader(full.Bytes()), int64(full.Len()), minio.PutObjectOptions{ContentType: "image/jpeg"})
			if err != nil {
				fail(w, 503)
				return
			}
			content = nil
		}
		var mid string
		e = db.QueryRow(r.Context(), `INSERT INTO media(estate_id,storage_key,content,thumbnail) VALUES($1,$2,$3,$4) RETURNING id::text`, id, key, content, thumbnail).Scan(&mid)
		if e != nil {
			fail(w, 500)
			return
		}
		respond(w, map[string]string{"url": "/api/media/" + mid, "thumbnail": "/api/media/" + mid + "?size=thumb"})
	})
	r.Get("/media/{id}", func(w http.ResponseWriter, r *http.Request) {
		var key string
		var content, thumb []byte
		var estate, state string
		e := db.QueryRow(r.Context(), `SELECT coalesce(m.storage_key,''),m.content,m.thumbnail,m.estate_id::text,e.state FROM media m JOIN estates e ON e.id=m.estate_id WHERE m.id=$1`, chi.URLParam(r, "id")).Scan(&key, &content, &thumb, &estate, &state)
		if e != nil || ((state == "Draft" || state == "Cataloging") && !catalogAccess(r, estate)) {
			fail(w, 404)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.URL.Query().Get("size") == "thumb" {
			w.Write(thumb)
			return
		}
		if key != "" {
			c, b, e := storage()
			if e != nil {
				fail(w, 503)
				return
			}
			obj, err := c.GetObject(r.Context(), b, key, minio.GetObjectOptions{})
			if err != nil {
				fail(w, 503)
				return
			}
			defer obj.Close()
			if _, e = io.Copy(w, obj); e != nil {
				return
			}
			return
		}
		w.Write(content)
	})
}
