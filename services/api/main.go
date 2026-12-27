package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"lotnight/internal/engine"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var db *pgxpool.Pool

type contextKey int

func uid(r *http.Request) string { v, _ := r.Context().Value(contextKey(1)).(string); return v }
func hash(s string) string       { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func token() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func respond(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, n int) { http.Error(w, http.StatusText(n), n) }
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		fail(w, 400)
		return false
	}
	return true
}
func auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Header.Get("Origin") != "" && r.Header.Get("Origin") != os.Getenv("WEB_ORIGIN") {
			fail(w, 403)
			return
		}
		if c, e := r.Cookie("lotnight_session"); e == nil {
			var id string
			_ = db.QueryRow(r.Context(), `SELECT s.user_id::text FROM sessions s JOIN users u ON u.id=s.user_id WHERE token_hash=$1 AND expires_at>now() AND NOT u.suspended`, hash(c.Value)).Scan(&id)
			r = r.WithContext(context.WithValue(r.Context(), contextKey(1), id))
		}
		next.ServeHTTP(w, r)
	})
}
func operator(r *http.Request, estate string) bool {
	var ok bool
	db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM estates e JOIN organization_members m ON m.organization_id=e.organization_id WHERE e.id=$1 AND m.user_id=$2 AND m.role IN ('admin','operator'))`, estate, uid(r)).Scan(&ok)
	return ok
}
func query(w http.ResponseWriter, r *http.Request, sql string, args ...any) {
	var raw []byte
	e := db.QueryRow(r.Context(), sql, args...).Scan(&raw)
	if e != nil {
		slog.Error("query failed", "error", e)
		fail(w, 404)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(raw)
}
func main() {
	var err error
	db, err = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer db.Close()
	stopRedis := startRedis(context.Background())
	defer stopRedis()
	if os.Getenv("DEMO_MODE") == "true" {
		if len(os.Getenv("DEMO_PASSWORD")) < 12 || len(os.Getenv("DEMO_PASSWORD")) > 72 {
			log.Fatal("DEMO_PASSWORD must contain 12–72 bytes when demo mode is enabled")
		}
		seed()
	}
	r := chi.NewRouter()
	r.Use(auth)
	r.Use(limit)
	operations(r)
	reportDetails(r)
	customerDocuments(r)
	dispositionTools(r)
	estateDocuments(r)
	pickupChanges(r)
	bidderManagement(r)
	registrations(r)
	payments(r)
	financial(r)
	authorize(r)
	printing(r)
	activity(r)
	analytics(r)
	catalog(r)
	catalogBulk(r)
	notifications(r)
	access(r)
	openapi(r)
	settings(r)
	demoBid(r)
	media(r)
	accounts(r)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		if db.Ping(r.Context()) != nil {
			fail(w, 503)
			return
		}
		respond(w, map[string]bool{"ok": true})
	})
	r.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Password string }
		if !decode(w, r, &in) {
			return
		}
		var id, ph string
		e := db.QueryRow(r.Context(), `SELECT id::text,password_hash FROM users WHERE email=$1 AND NOT suspended AND verified`, strings.ToLower(in.Email)).Scan(&id, &ph)
		if e != nil || bcrypt.CompareHashAndPassword([]byte(ph), []byte(in.Password)) != nil {
			fail(w, 401)
			return
		}
		t := token()
		_, e = db.Exec(r.Context(), `INSERT INTO sessions VALUES($1,$2,now()+interval '7 days')`, hash(t), id)
		if e != nil {
			fail(w, 500)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "lotnight_session", Value: t, Path: "/", HttpOnly: true, Secure: os.Getenv("COOKIE_SECURE") == "true", SameSite: http.SameSiteLaxMode, MaxAge: 604800})
		respond(w, map[string]bool{"ok": true})
	})
	r.Post("/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, e := r.Cookie("lotnight_session"); e == nil {
			db.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash=$1`, hash(c.Value))
		}
		http.SetCookie(w, &http.Cookie{Name: "lotnight_session", Path: "/", MaxAge: -1})
		respond(w, true)
	})
	r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			respond(w, nil)
			return
		}
		query(w, r, `SELECT jsonb_build_object('id',id,'email',email,'instanceAdmin',instance_admin,'role',coalesce((SELECT role FROM organization_members WHERE user_id=users.id LIMIT 1),'bidder')) FROM users WHERE id=$1`, uid(r))
	})
	r.Get("/estates", func(w http.ResponseWriter, r *http.Request) {
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(x)),'[]') FROM (SELECT id,slug,title,description,city,state,starts_at,premium_bps,tax_bps,currency,demo FROM estates WHERE state NOT IN ('Draft','Cataloging') OR organization_id IN (SELECT organization_id FROM organization_members WHERE user_id::text=$1) ORDER BY CASE WHEN slug='maplewood-estate' THEN 0 ELSE 1 END,title)x`, uid(r))
	})
	r.Get("/estates/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		query(w, r, `SELECT jsonb_build_object('estate',(to_jsonb(e)-'address')||CASE WHEN e.public_address OR EXISTS(SELECT 1 FROM organization_members m WHERE m.organization_id=e.organization_id AND m.user_id::text=$2 AND m.role IN ('admin','operator')) OR EXISTS(SELECT 1 FROM invoices i WHERE i.estate_id=e.id AND i.user_id::text=$2 AND i.status='paid') THEN jsonb_build_object('address',e.address) ELSE '{}'::jsonb END,'lots',coalesce((SELECT jsonb_agg((to_jsonb(l)-'winner'-'reserve')||jsonb_build_object('room',coalesce(r.name,'Unassigned'),'images',coalesce((SELECT jsonb_agg(li.url ORDER BY li.position) FROM lot_images li WHERE li.lot_id=l.id),CASE WHEN l.image<>'' THEN jsonb_build_array(l.image) ELSE '[]'::jsonb END)) ORDER BY l.number) FROM lots l LEFT JOIN estate_rooms r ON r.id=l.room_id WHERE l.estate_id=e.id),'[]'::jsonb),'serverTime',clock_timestamp()) FROM estates e WHERE (e.id::text=$1 OR e.slug=$1) AND (e.state NOT IN ('Draft','Cataloging') OR e.organization_id IN (SELECT organization_id FROM organization_members WHERE user_id::text=$2))`, id, uid(r))
	})
	r.Post("/estates", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Title, Description, City, Address, Timezone string }
		if !decode(w, r, &in) {
			return
		}
		var id string
		e := db.QueryRow(r.Context(), `INSERT INTO estates(organization_id,slug,title,description,city,address,timezone) SELECT organization_id,$2,$3,$4,$5,$6,$7 FROM organization_members WHERE user_id::text=$1 AND role IN ('admin','operator') LIMIT 1 RETURNING id::text`, uid(r), token()[:16], in.Title, in.Description, in.City, in.Address, in.Timezone).Scan(&id)
		if e != nil {
			fail(w, 403)
			return
		}
		respond(w, map[string]string{"id": id})
	})
	r.Post("/estates/{id}/lots", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !catalogAccess(r, id) {
			fail(w, 403)
			return
		}
		var in struct {
			Title, Description, Room, Category, Condition, Image string
			Opening, Increment                                   int64
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Title == "" || in.Opening <= 0 || in.Increment <= 0 {
			fail(w, 400)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		_, e = tx.Exec(r.Context(), `SELECT id FROM estates WHERE id=$1 FOR UPDATE`, id)
		if e != nil {
			fail(w, 400)
			return
		}
		var room string
		e = tx.QueryRow(r.Context(), `INSERT INTO estate_rooms(estate_id,name) VALUES($1,$2) ON CONFLICT(estate_id,name) DO UPDATE SET name=EXCLUDED.name RETURNING id::text`, id, in.Room).Scan(&room)
		if e != nil {
			fail(w, 400)
			return
		}
		var lot string
		e = tx.QueryRow(r.Context(), `INSERT INTO lots(estate_id,room_id,number,title,description,category,condition,image,opening,increment) SELECT $1,$2,coalesce(max(number),0)+1,$3,$4,$5,$6,$7,$8,$9 FROM lots WHERE estate_id=$1 RETURNING id::text`, id, room, in.Title, in.Description, in.Category, in.Condition, in.Image, in.Opening, in.Increment).Scan(&lot)
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, map[string]string{"id": lot})
	})
	r.Post("/estates/{id}/register", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		id := chi.URLParam(r, "id")
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var in struct{ Accepted bool }
		if !decode(w, r, &in) {
			return
		}
		var terms string
		var approval bool
		e = tx.QueryRow(r.Context(), "SELECT terms,approval_required FROM estates WHERE id=$1 AND state NOT IN ('Draft','Cataloging','Archived') FOR UPDATE", id).Scan(&terms, &approval)
		if e != nil || (terms != "" && !in.Accepted) {
			fail(w, 400)
			return
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO bidder_registrations(estate_id,user_id,approved,paddle) SELECT $1,$2,NOT $3,coalesce(max(paddle),0)+1 FROM bidder_registrations WHERE estate_id=$1 ON CONFLICT DO NOTHING`, id, uid(r), approval)
		if e == nil && terms != "" {
			_, e = tx.Exec(r.Context(), "INSERT INTO bidder_term_acceptances(estate_id,user_id,terms) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", id, uid(r), terms)
		}
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 400)
			return
		}
		respond(w, true)
	})
	r.Post("/lots/{id}/bid", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		var in struct {
			Maximum int64
			Key     string
		}
		if !decode(w, r, &in) {
			return
		}
		if engine.Bid(r.Context(), db, chi.URLParam(r, "id"), uid(r), in.Key, in.Maximum) != nil {
			fail(w, 409)
			return
		}
		respond(w, true)
	})
	r.Post("/estates/{id}/control", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		var in struct{ Action, Reason, Lot string }
		if !decode(w, r, &in) {
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var state string
		e = tx.QueryRow(r.Context(), `SELECT state FROM estates WHERE id=$1 FOR UPDATE`, id).Scan(&state)
		if e != nil {
			fail(w, 404)
			return
		}
		switch in.Action {
		case "publish":
			if state != "Draft" && state != "Cataloging" {
				fail(w, 409)
				return
			}
			_, e = tx.Exec(r.Context(), `UPDATE estates SET state='Preview' WHERE id=$1`, id)
		case "pickup", "disposition", "archive":
			next := map[string]string{"pickup": "Pickup", "disposition": "Disposition", "archive": "Archived"}[in.Action]
			prior := map[string]string{"pickup": "Settlement", "disposition": "Pickup", "archive": "Disposition"}[in.Action]
			if state != prior {
				fail(w, 409)
				return
			}
			var ready bool
			if tx.QueryRow(r.Context(), `SELECT NOT EXISTS(
      SELECT 1 FROM lots l WHERE l.estate_id=$1 AND l.state='SOLD' AND NOT EXISTS(SELECT 1 FROM invoices i WHERE i.estate_id=l.estate_id AND i.user_id=l.winner)
    ) AND CASE WHEN $2='archive' THEN
      NOT EXISTS(SELECT 1 FROM invoices WHERE estate_id=$1 AND status<>'paid')
      AND NOT EXISTS(SELECT 1 FROM lots l WHERE l.estate_id=$1 AND ((l.state='SOLD' AND NOT l.collected) OR (l.state='UNSOLD' AND NOT EXISTS(SELECT 1 FROM disposition_records d WHERE d.lot_id=l.id AND d.completed_at IS NOT NULL))))
    ELSE true END`, id, in.Action).Scan(&ready) != nil || !ready {
				fail(w, 409)
				return
			}
			_, e = tx.Exec(r.Context(), "UPDATE estates SET state=$2 WHERE id=$1", id, next)
		case "schedule":
			var ready bool
			if tx.QueryRow(r.Context(), "SELECT starts_at>clock_timestamp() AND auction_mode<>'preview' FROM estates WHERE id=$1", id).Scan(&ready) != nil || !ready || state != "Preview" {
				fail(w, 409)
				return
			}
			_, e = tx.Exec(r.Context(), "UPDATE estates SET state='Scheduled' WHERE id=$1", id)
		case "pause":
			if state != "Live" {
				fail(w, 409)
				return
			}
			_, e = tx.Exec(r.Context(), `UPDATE estates SET paused=true WHERE id=$1 AND NOT paused`, id)
			if e == nil {
				_, e = tx.Exec(r.Context(), `UPDATE lots SET remaining_ms=greatest(0,extract(epoch FROM deadline-clock_timestamp())*1000)::bigint,state='SCHEDULED' WHERE estate_id=$1 AND state IN ('OPEN','EXTENDED')`, id)
			}
		case "resume":
			if state != "Live" {
				fail(w, 409)
				return
			}
			var paused bool
			if tx.QueryRow(r.Context(), "SELECT paused FROM estates WHERE id=$1", id).Scan(&paused) != nil || !paused {
				fail(w, 409)
				return
			}
			_, e = tx.Exec(r.Context(), `UPDATE lots SET state='OPEN',deadline=clock_timestamp()+remaining_ms*interval '1 millisecond',remaining_ms=NULL WHERE estate_id=$1 AND state='SCHEDULED' AND remaining_ms IS NOT NULL`, id)
			if e == nil {
				_, e = tx.Exec(r.Context(), "UPDATE estates SET paused=false WHERE id=$1", id)
			}
		case "cancel":
			if strings.TrimSpace(in.Reason) == "" {
				fail(w, 400)
				return
			}
			tag, err := tx.Exec(r.Context(), `UPDATE lots SET state='CANCELLED' WHERE id=$1 AND estate_id=$2 AND state IN ('DRAFT','SCHEDULED','OPEN','EXTENDED')`, in.Lot, id)
			e = err
			if err == nil && tag.RowsAffected() == 0 {
				fail(w, 409)
				return
			}
		case "end":
			if state != "Live" {
				fail(w, 409)
				return
			}
			_, e = tx.Exec(r.Context(), `UPDATE lots SET state=CASE WHEN state IN ('OPEN','EXTENDED') AND winner IS NOT NULL AND price>=reserve THEN 'SOLD' WHEN state IN ('OPEN','EXTENDED') THEN 'UNSOLD' ELSE 'UNSOLD' END WHERE estate_id=$1 AND state IN ('DRAFT','SCHEDULED','OPEN','EXTENDED')`, id)
			if e == nil {
				_, e = tx.Exec(r.Context(), "UPDATE estates SET state='Settlement',paused=false WHERE id=$1", id)
			}
		case "open":
			var mode string
			if tx.QueryRow(r.Context(), "SELECT auction_mode FROM estates WHERE id=$1", id).Scan(&mode) != nil || mode == "preview" {
				fail(w, 409)
				return
			}
			var paused bool
			if tx.QueryRow(r.Context(), "SELECT paused FROM estates WHERE id=$1", id).Scan(&paused) != nil || paused {
				fail(w, 409)
				return
			}
			if state != "Preview" && state != "Live" && state != "Scheduled" {
				fail(w, 409)
				return
			}
			var active bool
			tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM lots WHERE estate_id=$1 AND state IN ('OPEN','EXTENDED'))`, id).Scan(&active)
			if active {
				fail(w, 409)
				return
			}
			_, e = tx.Exec(r.Context(), `UPDATE lots SET state='OPEN',deadline=clock_timestamp()+make_interval(secs=>(SELECT duration_seconds FROM estates WHERE id=$1)) WHERE id=(SELECT id FROM lots WHERE estate_id=$1 AND state IN ('DRAFT','SCHEDULED') ORDER BY number LIMIT 1)`, id)
			if e == nil {
				_, e = tx.Exec(r.Context(), `UPDATE estates SET state='Live' WHERE id=$1`, id)
			}
		default:
			fail(w, 400)
			return
		}
		if e == nil {
			_, e = tx.Exec(r.Context(), `INSERT INTO outbox_events(estate_id,kind,payload) VALUES($1,$2,'{}')`, id, "auction."+in.Action)
		}
		if e == nil {
			_, e = tx.Exec(r.Context(), `INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,$3)`, id, uid(r), in.Action+" "+in.Reason+" "+in.Lot)
		}
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Get("/ws/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		var ok bool
		db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM estates e WHERE e.id=$1 AND e.state NOT IN ('Draft','Cataloging') AND (EXISTS(SELECT 1 FROM bidder_registrations b WHERE b.estate_id=e.id AND b.user_id=$2 AND b.approved) OR EXISTS(SELECT 1 FROM organization_members m WHERE m.organization_id=e.organization_id AND m.user_id=$2 AND m.role IN ('admin','operator'))))`, id, uid(r)).Scan(&ok)
		if !ok {
			fail(w, 403)
			return
		}
		c, e := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{strings.TrimPrefix(os.Getenv("WEB_ORIGIN"), "http://"), strings.TrimPrefix(os.Getenv("WEB_ORIGIN"), "https://")}})
		if e != nil {
			return
		}
		defer c.CloseNow()
		ctx := c.CloseRead(r.Context())
		wake, unsubscribe := hub.subscribe(id)
		defer unsubscribe()
		send := func(v any) bool {
			b, _ := json.Marshal(v)
			wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			return c.Write(wctx, websocket.MessageText, b) == nil
		}
		var seq int64
		if err := db.QueryRow(ctx, `SELECT coalesce(max(seq),0) FROM outbox_events WHERE estate_id=$1`, id).Scan(&seq); err != nil {
			return
		}
		if !send(map[string]any{"kind": "connection.resynced", "seq": seq, "serverTime": time.Now().UTC()}) {
			return
		}
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		heartbeat := time.NewTicker(20 * time.Second)
		defer heartbeat.Stop()
		for {
			notified := false
			select {
			case <-ctx.Done():
				return
			case <-heartbeat.C:
				pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err := c.Ping(pctx)
				cancel()
				if err != nil {
					return
				}
				if !send(map[string]any{"kind": "connection.resynced", "seq": seq, "serverTime": time.Now().UTC()}) {
					return
				}
				continue
			case <-wake:
				notified = true
			case <-ticker.C:

			}
			rows, err := db.Query(ctx, `SELECT seq,kind,payload FROM outbox_events WHERE estate_id=$1 AND seq>$2 ORDER BY seq LIMIT 100`, id, seq)
			if err != nil {
				return
			}
			type event struct {
				Seq     int64           `json:"seq"`
				Kind    string          `json:"kind"`
				Payload json.RawMessage `json:"payload"`
			}
			var events []event
			for rows.Next() {
				var ev event
				if rows.Scan(&ev.Seq, &ev.Kind, &ev.Payload) != nil {
					rows.Close()
					return
				}
				events = append(events, ev)
			}
			rows.Close()
			for _, ev := range events {
				if !send(ev) {
					return
				}
				seq = ev.Seq
			}
			if notified || len(events) > 0 {
				if !send(map[string]any{"kind": "connection.resynced", "seq": seq, "serverTime": time.Now().UTC()}) {
					return
				}
			}
		}

	})
	slog.Info("API listening", "address", ":8080")
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	handler, stop := instrument(r)
	defer stop()
	err = http.ListenAndServe(addr, handler)
	if !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}
}
