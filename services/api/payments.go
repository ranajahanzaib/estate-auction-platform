package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

func payments(r chi.Router) {
	r.Post("/invoices/{id}/checkout", func(w http.ResponseWriter, r *http.Request) {
		secret := os.Getenv("STRIPE_SECRET_KEY")
		if secret == "" || uid(r) == "" {
			fail(w, 503)
			return
		}
		id := chi.URLParam(r, "id")
		amount, currency, e := reserveMode(r, id, "automatic")
		if e != nil {
			fail(w, 403)
			return
		}
		origin := os.Getenv("WEB_ORIGIN")
		form := url.Values{"mode": {"payment"}, "success_url": {origin + "/?account=invoices"}, "cancel_url": {origin + "/?account=invoices"}, "client_reference_id": {id}, "metadata[invoice_id]": {id}, "payment_intent_data[metadata][invoice_id]": {id}, "line_items[0][price_data][currency]": {currency}, "line_items[0][price_data][unit_amount]": {strconv.FormatInt(amount, 10)}, "line_items[0][price_data][product_data][name]": {"LotNight estate invoice"}, "line_items[0][quantity]": {"1"}}
		req, _ := http.NewRequestWithContext(r.Context(), "POST", "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(form.Encode()))
		req.SetBasicAuth(secret, "")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Idempotency-Key", "lotnight-checkout-"+id)
		res, e := (&http.Client{Timeout: 15 * time.Second}).Do(req)
		if e != nil {
			fail(w, 502)
			return
		}
		defer res.Body.Close()
		var out struct {
			URL string `json:"url"`
		}
		if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&out) != nil || out.URL == "" {
			fail(w, 502)
			return
		}
		respond(w, out)
	})
	r.Post("/webhooks/stripe", func(w http.ResponseWriter, r *http.Request) {
		secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
		if secret == "" {
			fail(w, 503)
			return
		}
		body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if e != nil {
			fail(w, 400)
			return
		}
		var stamp string
		var signatures []string
		for _, p := range strings.Split(r.Header.Get("Stripe-Signature"), ",") {
			kv := strings.SplitN(p, "=", 2)
			if len(kv) != 2 {
				continue
			}
			if kv[0] == "t" {
				stamp = kv[1]
			}
			if kv[0] == "v1" {
				signatures = append(signatures, kv[1])
			}
		}
		ts, e := strconv.ParseInt(stamp, 10, 64)
		if e != nil || time.Since(time.Unix(ts, 0)).Abs() > 5*time.Minute {
			fail(w, 400)
			return
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(stamp + "."))
		mac.Write(body)
		expected := hex.EncodeToString(mac.Sum(nil))
		valid := false
		for _, s := range signatures {
			valid = valid || hmac.Equal([]byte(s), []byte(expected))
		}
		if !valid {
			fail(w, 400)
			return
		}
		var event struct {
			ID   string `json:"id"`
			Type string `json:"type"`
			Data struct {
				Object struct {
					ID            string `json:"id"`
					PaymentStatus string `json:"payment_status"`
					PaymentIntent string `json:"payment_intent"`
					Received      int64  `json:"amount_received"`
					Capturable    int64  `json:"amount_capturable"`
					RefundAmount  int64  `json:"amount"`
					Status        string `json:"status"`
					Amount        int64  `json:"amount_total"`
					Currency      string `json:"currency"`
					Metadata      struct {
						Invoice string `json:"invoice_id"`
						Refund  string `json:"refund_id"`
					} `json:"metadata"`
				} `json:"object"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &event) != nil || event.ID == "" {
			fail(w, 400)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		tag, e := tx.Exec(r.Context(), `INSERT INTO webhook_events(provider,event_id) VALUES('stripe',$1) ON CONFLICT DO NOTHING`, event.ID)
		if e != nil {
			fail(w, 500)
			return
		}
		if tag.RowsAffected() == 0 {
			respond(w, true)
			return
		}
		o := event.Data.Object
		switch event.Type {
		case "checkout.session.completed", "checkout.session.async_payment_succeeded", "payment_intent.succeeded":
			paid := o.PaymentStatus == "paid"
			amount := o.Amount
			pi := o.PaymentIntent
			if event.Type == "payment_intent.succeeded" {
				paid = o.Status == "succeeded"
				amount = o.Received
				pi = o.ID
			}
			if paid {
				if pi == "" {
					fail(w, 409)
					return
				}
				var total int64
				var currency string
				e = tx.QueryRow(r.Context(), `SELECT i.hammer+i.premium+i.tax,lower(i.currency) FROM invoices i JOIN estates e ON e.id=i.estate_id WHERE i.id=$1 AND NOT e.demo FOR UPDATE OF i`, o.Metadata.Invoice).Scan(&total, &currency)
				if e != nil || total != amount || currency != o.Currency {
					fail(w, 409)
					return
				}
				_, e = tx.Exec(r.Context(), `INSERT INTO payments(invoice_id,provider_ref,provider_payment_id,amount) VALUES($1,$2,$3,$4) ON CONFLICT(provider_ref) DO NOTHING`, o.Metadata.Invoice, "stripe:"+pi, pi, total)
				if e == nil {
					_, e = tx.Exec(r.Context(), "UPDATE invoices SET status='paid' WHERE id=$1 AND status='pending'", o.Metadata.Invoice)
				}
				if e == nil {
					_, e = tx.Exec(r.Context(), "UPDATE payment_authorizations SET status='captured' WHERE provider_payment_id=$1", pi)
				}
			}
		case "payment_intent.amount_capturable_updated":
			var total int64
			var currency string
			e = tx.QueryRow(r.Context(), `SELECT i.hammer+i.premium+i.tax,lower(i.currency) FROM invoices i JOIN estates e ON e.id=i.estate_id WHERE i.id=$1 AND NOT e.demo FOR UPDATE OF i`, o.Metadata.Invoice).Scan(&total, &currency)
			if e != nil || total != o.Capturable || currency != o.Currency {
				fail(w, 409)
				return
			}
			_, e = tx.Exec(r.Context(), `INSERT INTO payment_authorizations(invoice_id,provider_payment_id,amount,status) VALUES($1,$2,$3,'authorized') ON CONFLICT(provider_payment_id) DO NOTHING`, o.Metadata.Invoice, o.ID, total)
		case "payment_intent.canceled":
			_, e = tx.Exec(r.Context(), "UPDATE payment_authorizations SET status='cancelled' WHERE provider_payment_id=$1 AND status='authorized'", o.ID)
		case "refund.updated", "refund.created", "refund.failed":
			if o.Metadata.Refund != "" && (o.Status == "succeeded" || o.Status == "failed" || o.Status == "canceled") {
				tag, err := tx.Exec(r.Context(), `UPDATE refunds f SET status=$2,provider_ref=$3 FROM payments p WHERE f.id=$1 AND f.payment_id=p.id AND f.amount=$4 AND p.provider_payment_id=$5 AND (f.provider_ref IS NULL OR f.provider_ref=$3)`, o.Metadata.Refund, o.Status, o.ID, o.RefundAmount, o.PaymentIntent)
				e = err
				if e == nil && tag.RowsAffected() != 1 {
					fail(w, 409)
					return
				}
			}
		}
		if e != nil {
			fail(w, 500)
			return
		}
		if e = tx.Commit(r.Context()); e != nil {
			fail(w, 500)
			return
		}
		respond(w, fmt.Sprint("ok"))
	})
}
