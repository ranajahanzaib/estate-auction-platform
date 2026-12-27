package main

import (
	"lotnight/internal/notify"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

func operations(r chi.Router) {
	r.Post("/auth/register", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Password string }
		if !decode(w, r, &in) {
			return
		}
		in.Email = strings.ToLower(strings.TrimSpace(in.Email))
		if !strings.Contains(in.Email, "@") || len(in.Password) < 12 || len(in.Password) > 72 {
			fail(w, 400)
			return
		}
		h, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if e != nil {
			fail(w, 400)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var id string
		e = tx.QueryRow(r.Context(), `INSERT INTO users(email,password_hash,verified) VALUES($1,$2,$3) RETURNING id::text`, in.Email, string(h), os.Getenv("DEMO_MODE") == "true").Scan(&id)
		if e != nil {
			fail(w, 409)
			return
		}
		if os.Getenv("DEMO_MODE") != "true" {
			if queueToken(tx, r, id, in.Email, "verify") != nil {
				fail(w, 500)
				return
			}
		}
		if tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Get("/estates/{id}/invoices", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(i)||jsonb_build_object(
 'payments',coalesce((SELECT jsonb_agg(to_jsonb(p)) FROM payments p WHERE p.invoice_id=i.id),'[]'),
 'authorizations',coalesce((SELECT jsonb_agg(to_jsonb(a)) FROM payment_authorizations a WHERE a.invoice_id=i.id),'[]'),
 'refunds',coalesce((SELECT jsonb_agg(to_jsonb(f)) FROM refunds f JOIN payments p ON p.id=f.payment_id WHERE p.invoice_id=i.id),'[]'))),'[]') FROM invoices i WHERE estate_id=$1`, id)
	})
	r.Get("/estates/{id}/pickups", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !roleFor(r, id, []string{"admin", "operator", "attendant"}) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(p)||jsonb_build_object('bookings',coalesce((SELECT jsonb_agg(jsonb_build_object('id',b.id,'pass',b.pass,'heavy',b.heavy,'collector',(SELECT collector_name FROM pickup_authorizations a WHERE a.booking_id=b.id),'lots',(SELECT jsonb_agg(jsonb_build_object('id',l.id,'number',l.number,'title',l.title,'collected',l.collected)) FROM invoice_items ii JOIN lots l ON l.id=ii.lot_id WHERE ii.invoice_id=b.invoice_id))) FROM pickup_bookings b WHERE b.window_id=p.id),'[]'::jsonb))),'[]') FROM pickup_windows p WHERE estate_id=$1`, id)
	})
	r.Get("/estates/{id}/reports", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !roleFor(r, id, []string{"admin", "operator", "owner"}) {
			fail(w, 403)
			return
		}
		query(w, r, `WITH inv AS (SELECT * FROM invoices WHERE estate_id=$1),
 pay AS (SELECT p.* FROM payments p JOIN inv i ON i.id=p.invoice_id),
 ref AS (SELECT f.* FROM refunds f JOIN pay p ON p.id=f.payment_id WHERE f.status='succeeded'),
 totals AS (SELECT coalesce(sum(amount),0) AS paid,coalesce(sum(processing_fee),0) AS fees,count(*) FILTER(WHERE processing_fee IS NULL) AS missing FROM pay),
 sale AS (SELECT coalesce(sum(price) FILTER(WHERE state='SOLD'),0) AS hammer FROM lots WHERE estate_id=$1)
 SELECT jsonb_build_object(
 'inventory',count(*),'sold',count(*) FILTER(WHERE state='SOLD'),'unsold',count(*) FILTER(WHERE state='UNSOLD'),
 'collected',count(*) FILTER(WHERE collected),'uncollected',count(*) FILTER(WHERE state='SOLD' AND NOT collected),
 'hammer',(SELECT hammer FROM sale),'premium',coalesce((SELECT sum(premium) FROM inv),0),'tax',coalesce((SELECT sum(tax) FROM inv),0),
 'paid',(SELECT paid FROM totals),'outstanding',coalesce((SELECT sum(hammer+premium+tax) FROM inv WHERE status='pending'),0),
 'refunds',coalesce((SELECT sum(amount) FROM ref),0),'processingFees',CASE WHEN (SELECT missing FROM totals)=0 THEN (SELECT fees FROM totals) ELSE NULL END,
 'operatorCommission',(SELECT hammer*e.commission_bps/10000 FROM sale JOIN estates e ON e.id=$1),
 'netEstateProceeds',CASE WHEN (SELECT missing FROM totals)=0 AND NOT EXISTS(SELECT 1 FROM ref) AND NOT EXISTS(SELECT 1 FROM inv WHERE status<>'paid') THEN
 (SELECT coalesce(sum(i.hammer),0) FROM inv i WHERE i.status='paid')-(SELECT fees FROM totals)-coalesce((SELECT sum(amount) FROM ref),0)-(SELECT hammer*e.commission_bps/10000 FROM sale JOIN estates e ON e.id=$1)
 ELSE NULL END,
 'dispositions',coalesce((SELECT jsonb_object_agg(disposition,n) FROM (SELECT disposition,count(*) n FROM lots WHERE estate_id=$1 AND disposition<>'' GROUP BY disposition)d),'{}'::jsonb))
 FROM lots WHERE estate_id=$1`, id)
	})
	r.Get("/account/invoices", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(i)||jsonb_build_object('demo',e.demo)),'[]') FROM invoices i JOIN estates e ON e.id=i.estate_id WHERE i.user_id=$1`, uid(r))
	})
	r.Post("/invoices/{id}/simulate", func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("DEMO_MODE") != "true" {
			fail(w, 403)
			return
		}
		id := chi.URLParam(r, "id")
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var amount int64
		e = tx.QueryRow(r.Context(), `SELECT i.hammer+i.premium+i.tax FROM invoices i JOIN estates e ON e.id=i.estate_id WHERE i.id=$1 AND i.user_id=$2 AND i.status='pending' AND e.demo FOR UPDATE OF i`, id, uid(r)).Scan(&amount)
		if e != nil {
			fail(w, 403)
			return
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO payments(invoice_id,provider_ref,amount) VALUES($1,$2,$3)`, id, "demo:"+id, amount)
		if e == nil {
			_, e = tx.Exec(r.Context(), `UPDATE invoices SET status='paid' WHERE id=$1`, id)
		}
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Get("/estates/{id}/windows", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(p)||jsonb_build_object('remaining',p.capacity-(SELECT count(*) FROM pickup_bookings b WHERE b.window_id=p.id),'heavy_remaining',p.heavy_capacity-(SELECT count(*) FROM pickup_bookings b WHERE b.window_id=p.id AND b.heavy))),'[]') FROM pickup_windows p JOIN estates e ON e.id=p.estate_id WHERE p.estate_id=$1 AND e.state<>'Draft'`, id)
	})
	r.Post("/invoices/{id}/book", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Window string
			Heavy  bool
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
		var capacity, heavyCapacity int
		e = tx.QueryRow(r.Context(), `SELECT p.capacity,p.heavy_capacity FROM pickup_windows p JOIN invoices i ON i.estate_id=p.estate_id WHERE p.id=$1 AND i.id=$2 AND i.user_id=$3 AND i.status='paid' AND p.starts_at>now() FOR UPDATE OF p`, in.Window, chi.URLParam(r, "id"), uid(r)).Scan(&capacity, &heavyCapacity)
		if e != nil {
			fail(w, 403)
			return
		}
		var n, h int
		if tx.QueryRow(r.Context(), `SELECT count(*),count(*) FILTER(WHERE heavy) FROM pickup_bookings WHERE window_id=$1`, in.Window).Scan(&n, &h) != nil {
			fail(w, 500)
			return
		}
		if n >= capacity || (in.Heavy && h >= heavyCapacity) {
			fail(w, 409)
			return
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO pickup_bookings(window_id,invoice_id,heavy) VALUES($1,$2,$3)`, in.Window, chi.URLParam(r, "id"), in.Heavy)
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 409)
			return
		}
		respond(w, true)
	})
	r.Get("/account/pickups", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(b)||jsonb_build_object('starts_at',p.starts_at,'estate_id',i.estate_id,'reschedule_minutes',p.reschedule_minutes,'collector',(SELECT collector_name FROM pickup_authorizations a WHERE a.booking_id=b.id))),'[]') FROM pickup_bookings b JOIN invoices i ON i.id=b.invoice_id JOIN pickup_windows p ON p.id=b.window_id WHERE i.user_id=$1`, uid(r))
	})
	r.Post("/estates/{id}/collect", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !roleFor(r, id, []string{"admin", "operator", "attendant"}) {
			fail(w, 403)
			return
		}
		var in struct{ Pass, Lot string }
		if !decode(w, r, &in) {
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		tag, e := tx.Exec(r.Context(), `UPDATE lots l SET collected=true FROM pickup_bookings b JOIN invoices i ON i.id=b.invoice_id WHERE b.pass=$1 AND i.status='paid' AND i.estate_id=$2 AND l.id=$3 AND l.estate_id=i.estate_id AND l.winner=i.user_id AND l.state='SOLD' AND NOT l.collected`, in.Pass, id, in.Lot)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409)
			return
		}
		_, e = tx.Exec(r.Context(), `INSERT INTO collection_records(lot_id,booking_id,attendant_id) SELECT $1,id,$2 FROM pickup_bookings WHERE pass=$3`, in.Lot, uid(r), in.Pass)
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Post("/estates/{id}/disposition", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		var in struct{ Lot, Method, Notes string }
		if !decode(w, r, &in) {
			return
		}
		switch in.Method {
		case "donation", "buyout", "secondary auction", "retention", "recycling", "disposal":
		default:
			fail(w, 400)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		tag, e := tx.Exec(r.Context(), `UPDATE lots SET disposition=$1 WHERE id=$2 AND estate_id=$3 AND state='UNSOLD' AND disposition=''`, in.Method, in.Lot, id)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409)
			return
		}
		_, e = tx.Exec(r.Context(), "INSERT INTO disposition_records(lot_id,method,notes,recorded_by) VALUES($1,$2,$3,$4)", in.Lot, in.Method, in.Notes, uid(r))
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Get("/time", func(w http.ResponseWriter, r *http.Request) { respond(w, time.Now().UTC()) })
}

func reportDetails(r chi.Router) {
	r.Get("/estates/{id}/report-lines", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !roleFor(r, id, []string{"admin", "operator", "owner"}) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY x.number),'[]') FROM (
   SELECT l.number,l.title,coalesce(r.name,'Unassigned') room,l.state,
    CASE WHEN l.state='SOLD' THEN l.price ELSE 0 END hammer,l.collected,l.disposition,
    i.id invoice_id,i.status invoice_status,ii.amount invoice_lot_amount,
    coalesce((SELECT jsonb_agg(jsonb_build_object('id',p.id,'amount',p.amount,'processing_fee',p.processing_fee)) FROM payments p WHERE p.invoice_id=i.id),'[]') payments,
    coalesce((SELECT jsonb_agg(jsonb_build_object('amount',f.amount,'status',f.status)) FROM refunds f JOIN payments p ON p.id=f.payment_id WHERE p.invoice_id=i.id),'[]') refunds
   FROM lots l LEFT JOIN estate_rooms r ON r.id=l.room_id LEFT JOIN invoice_items ii ON ii.lot_id=l.id LEFT JOIN invoices i ON i.id=ii.invoice_id WHERE l.estate_id=$1
  ) x`, id)
	})
}

func pickupChanges(r chi.Router) {
	r.Post("/account/pickups/{id}/collector", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		var in struct{ Name string }
		if !decode(w, r, &in) {
			return
		}
		if len(in.Name) < 2 || len(in.Name) > 200 {
			fail(w, 400)
			return
		}
		tag, e := db.Exec(r.Context(), `INSERT INTO pickup_authorizations(booking_id,collector_name)
   SELECT b.id,$3 FROM pickup_bookings b JOIN invoices i ON i.id=b.invoice_id JOIN pickup_windows p ON p.id=b.window_id
   WHERE b.id=$1 AND i.user_id=$2 AND p.starts_at>now()
   ON CONFLICT(booking_id) DO UPDATE SET collector_name=EXCLUDED.collector_name,authorized_at=now()`, chi.URLParam(r, "id"), uid(r), in.Name)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409)
			return
		}
		respond(w, true)
	})
	r.Post("/account/pickups/{id}/reschedule", func(w http.ResponseWriter, r *http.Request) {
		if uid(r) == "" {
			fail(w, 401)
			return
		}
		var in struct {
			Window string
			Heavy  bool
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
		var old, estate string
		e = tx.QueryRow(r.Context(), `SELECT b.window_id::text,i.estate_id::text FROM pickup_bookings b JOIN invoices i ON i.id=b.invoice_id JOIN pickup_windows p ON p.id=b.window_id
   WHERE b.id=$1 AND i.user_id=$2 AND i.status='paid' AND p.starts_at-now()>p.reschedule_minutes*interval '1 minute' FOR UPDATE OF b`, chi.URLParam(r, "id"), uid(r)).Scan(&old, &estate)
		if e != nil || old == in.Window {
			fail(w, 409)
			return
		}
		var capacity, heavyCapacity int
		e = tx.QueryRow(r.Context(), `SELECT capacity,heavy_capacity FROM pickup_windows WHERE id=$1 AND estate_id=$2 AND starts_at>now() FOR UPDATE`, in.Window, estate).Scan(&capacity, &heavyCapacity)
		if e != nil {
			fail(w, 409)
			return
		}
		var n, h int
		if tx.QueryRow(r.Context(), "SELECT count(*),count(*) FILTER(WHERE heavy) FROM pickup_bookings WHERE window_id=$1", in.Window).Scan(&n, &h) != nil || n >= capacity || (in.Heavy && h >= heavyCapacity) {
			fail(w, 409)
			return
		}
		_, e = tx.Exec(r.Context(), "UPDATE pickup_bookings SET window_id=$2,heavy=$3 WHERE id=$1", chi.URLParam(r, "id"), in.Window, in.Heavy)
		if e == nil {
			_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,'pickup rescheduled')", estate, uid(r))
		}
		if e == nil {
			e = notify.Add(r.Context(), tx, uid(r), "pickup schedule change", "Your pickup has been rescheduled.", "reschedule:"+token())
		}
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
}
