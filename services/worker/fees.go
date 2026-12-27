package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func reconcileFees(ctx context.Context, db *pgxpool.Pool) {
	secret := os.Getenv("STRIPE_SECRET_KEY")
	if secret == "" {
		return
	}
	rows, e := db.Query(ctx, "SELECT id::text,provider_payment_id FROM payments WHERE processing_fee IS NULL AND provider_payment_id IS NOT NULL LIMIT 50")
	if e != nil {
		return
	}
	type payment struct{ id, pi string }
	var list []payment
	for rows.Next() {
		var p payment
		if rows.Scan(&p.id, &p.pi) != nil {
			rows.Close()
			return
		}
		list = append(list, p)
	}
	rows.Close()
	client := http.Client{Timeout: 10 * time.Second}
	for _, p := range list {
		req, e := http.NewRequestWithContext(ctx, "GET", "https://api.stripe.com/v1/payment_intents/"+url.PathEscape(p.pi)+"?expand[]=latest_charge.balance_transaction", nil)
		if e != nil {
			continue
		}
		req.SetBasicAuth(secret, "")
		res, e := client.Do(req)
		if e != nil {
			continue
		}
		var out struct {
			LatestCharge struct {
				BalanceTransaction *struct {
					Fee int64 `json:"fee"`
				} `json:"balance_transaction"`
			} `json:"latest_charge"`
		}
		e = json.NewDecoder(res.Body).Decode(&out)
		res.Body.Close()
		if res.StatusCode != 200 || e != nil || out.LatestCharge.BalanceTransaction == nil {
			continue
		}
		db.Exec(ctx, "UPDATE payments SET processing_fee=$2 WHERE id=$1 AND processing_fee IS NULL", p.id, out.LatestCharge.BalanceTransaction.Fee)
	}
}
