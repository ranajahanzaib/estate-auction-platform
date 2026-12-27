package main

import (
	"net/http"
	"net/url"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func authorize(r chi.Router) {
	r.Post("/invoices/{id}/authorize", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		amount, currency, e := reserveMode(r, id, "manual")
		if e != nil || os.Getenv("STRIPE_SECRET_KEY") == "" {
			fail(w, 403)
			return
		}
		origin := os.Getenv("WEB_ORIGIN")
		form := url.Values{"mode": {"payment"}, "success_url": {origin + "/?account=invoices"}, "cancel_url": {origin + "/?account=invoices"}, "client_reference_id": {id}, "metadata[invoice_id]": {id}, "payment_intent_data[capture_method]": {"manual"}, "payment_intent_data[metadata][invoice_id]": {id}, "line_items[0][price_data][currency]": {currency}, "line_items[0][price_data][unit_amount]": {strconv.FormatInt(amount, 10)}, "line_items[0][price_data][product_data][name]": {"LotNight invoice authorization"}, "line_items[0][quantity]": {"1"}}
		out, e := stripePost(r.Context(), "checkout/sessions", "authorize-"+id, form)
		if e != nil {
			fail(w, 502)
			return
		}
		link, _ := out["url"].(string)
		if link == "" {
			fail(w, 502)
			return
		}
		respond(w, map[string]string{"url": link})
	})
}
