package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

func stripePost(ctx context.Context, path, key string, form url.Values) (map[string]any, error) {
	req, e := http.NewRequestWithContext(ctx, "POST", "https://api.stripe.com/v1/"+path, strings.NewReader(form.Encode()))
	if e != nil {
		return nil, e
	}
	req.SetBasicAuth(os.Getenv("STRIPE_SECRET_KEY"), "")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", key)
	res, e := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		return nil, errProvider
	}
	var out map[string]any
	e = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out)
	return out, e
}

type providerError string

func (e providerError) Error() string { return string(e) }

const errProvider = providerError("payment provider request failed")

func financial(r chi.Router) {
	r.Post("/invoices/{id}/capture", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var pi, estate string
		e := db.QueryRow(r.Context(), `SELECT a.provider_payment_id,i.estate_id::text FROM payment_authorizations a JOIN invoices i ON i.id=a.invoice_id JOIN estates e ON e.id=i.estate_id WHERE i.id=$1 AND a.status='authorized' AND NOT e.demo ORDER BY a.created_at DESC LIMIT 1`, id).Scan(&pi, &estate)
		if e != nil || !operator(r, estate) || os.Getenv("STRIPE_SECRET_KEY") == "" {
			fail(w, 403)
			return
		}
		_, e = stripePost(r.Context(), "payment_intents/"+url.PathEscape(pi)+"/capture", "capture-"+pi, url.Values{})
		if e != nil {
			fail(w, 502)
			return
		}
		respond(w, true)
	})
	r.Post("/payments/{id}/refund", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Amount      int64
			Reason, Key string
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Amount <= 0 || len(in.Reason) < 3 || len(in.Key) < 8 || len(in.Key) > 100 {
			fail(w, 400)
			return
		}
		id := chi.URLParam(r, "id")
		var estate, pi string
		var demo bool
		e := db.QueryRow(r.Context(), `SELECT i.estate_id::text,coalesce(p.provider_payment_id,''),e.demo FROM payments p JOIN invoices i ON i.id=p.invoice_id JOIN estates e ON e.id=i.estate_id WHERE p.id=$1`, id).Scan(&estate, &pi, &demo)
		if e != nil || !operator(r, estate) || demo || pi == "" || os.Getenv("STRIPE_SECRET_KEY") == "" {
			fail(w, 403)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var paid, used int64
		if tx.QueryRow(r.Context(), "SELECT amount FROM payments WHERE id=$1 FOR UPDATE", id).Scan(&paid) != nil {
			fail(w, 404)
			return
		}
		if tx.QueryRow(r.Context(), "SELECT coalesce(sum(amount),0) FROM refunds WHERE payment_id=$1 AND status IN ('pending','succeeded') AND request_key IS DISTINCT FROM $2", id, in.Key).Scan(&used) != nil || in.Amount > paid-used {
			fail(w, 409)
			return
		}
		var refund string
		e = tx.QueryRow(r.Context(), `INSERT INTO refunds(payment_id,amount,reason,request_key) VALUES($1,$2,$3,$4) ON CONFLICT(request_key) DO UPDATE SET request_key=EXCLUDED.request_key WHERE refunds.payment_id=EXCLUDED.payment_id AND refunds.amount=EXCLUDED.amount AND refunds.reason=EXCLUDED.reason RETURNING id::text`, id, in.Amount, in.Reason, in.Key).Scan(&refund)
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 409)
			return
		}
		out, e := stripePost(r.Context(), "refunds", "refund-"+refund, url.Values{"payment_intent": {pi}, "amount": {strconv.FormatInt(in.Amount, 10)}, "metadata[refund_id]": {refund}})
		if e != nil {
			fail(w, 502)
			return
		}
		ref, _ := out["id"].(string)
		if ref == "" {
			fail(w, 502)
			return
		}
		_, e = db.Exec(r.Context(), "UPDATE refunds SET provider_ref=coalesce(provider_ref,$2) WHERE id=$1", refund, ref)
		if e != nil {
			fail(w, 500)
			return
		}
		respond(w, map[string]string{"id": refund, "status": "pending"})
	})
}

// Reserve one checkout mode per invoice so separate sessions cannot charge it twice.
func reserveMode(r *http.Request, id, mode string) (int64, string, error) {
	var amount int64
	var currency string
	e := db.QueryRow(r.Context(), "UPDATE invoices i SET payment_mode=$3 FROM estates e WHERE i.id=$1 AND i.user_id=$2 AND i.estate_id=e.id AND NOT e.demo AND i.status='pending' AND (i.payment_mode IS NULL OR i.payment_mode=$3) RETURNING i.hammer+i.premium+i.tax,lower(i.currency)", id, uid(r), mode).Scan(&amount, &currency)
	return amount, currency, e
}
