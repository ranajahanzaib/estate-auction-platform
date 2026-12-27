package main

import (
	"context"
	"lotnight/internal/notify"

	"github.com/jackc/pgx/v5/pgxpool"
)

func invoiceNotifications(ctx context.Context, db *pgxpool.Pool) {
	rows, e := db.Query(ctx, `SELECT i.id::text,i.user_id::text FROM invoices i WHERE NOT EXISTS(SELECT 1 FROM notifications n WHERE n.dedupe_key='invoice:'||i.id::text) LIMIT 100`)
	if e != nil {
		return
	}
	type item struct{ id, user string }
	var items []item
	for rows.Next() {
		var v item
		if rows.Scan(&v.id, &v.user) != nil {
			rows.Close()
			return
		}
		items = append(items, v)
	}
	rows.Close()
	for _, v := range items {
		tx, e := db.Begin(ctx)
		if e != nil {
			continue
		}
		e = notify.Add(ctx, tx, v.user, "invoice", "Your estate invoice is available in your LotNight account.", "invoice:"+v.id)
		if e == nil {
			e = tx.Commit(ctx)
		}
		if e != nil {
			tx.Rollback(ctx)
		}
	}
}

func activityNotifications(ctx context.Context, db *pgxpool.Pool) {
	rows, e := db.Query(ctx, `WITH candidates AS (
 SELECT b.user_id,'upcoming' kind,'Your registered auction is starting soon.' body,'upcoming:'||e.id||':'||b.user_id key
 FROM bidder_registrations b JOIN estates e ON e.id=b.estate_id WHERE e.state='Scheduled' AND e.starts_at BETWEEN now() AND now()+interval '24 hours'
 UNION ALL
 SELECT w.user_id,'watched lot','A watched lot is open for bidding.','watched:'||l.id||':'||w.user_id
 FROM watchlists w JOIN lots l ON l.id=w.lot_id WHERE l.state IN ('OPEN','EXTENDED')
 UNION ALL
 SELECT i.user_id,'results','Your auction results are available in your account.','results:'||i.estate_id||':'||i.user_id
 FROM invoices i JOIN estates e ON e.id=i.estate_id WHERE e.state IN ('Settlement','Pickup','Disposition','Archived')
 UNION ALL
 SELECT i.user_id,'payment confirmation','Your invoice has been paid.','paid:'||i.id
 FROM invoices i WHERE i.status='paid'
 UNION ALL
 SELECT i.user_id,'payment reminder','Your unpaid invoice is approaching its payment deadline.','payment-reminder:'||i.id
 FROM invoices i WHERE i.status='pending' AND i.due_at BETWEEN now() AND now()+interval '24 hours'
 UNION ALL
 SELECT i.user_id,'pickup confirmation','Your pickup has been booked.','booking:'||b.id
 FROM pickup_bookings b JOIN invoices i ON i.id=b.invoice_id
 UNION ALL
 SELECT i.user_id,'pickup reminder','Your scheduled pickup is approaching.','reminder:'||b.id||':'||p.id
 FROM pickup_bookings b JOIN invoices i ON i.id=b.invoice_id JOIN pickup_windows p ON p.id=b.window_id WHERE p.starts_at BETWEEN now() AND now()+interval '24 hours'
 UNION ALL
 SELECT i.user_id,'collection complete','All your purchased lots have been collected.','collected:'||i.id
 FROM invoices i WHERE EXISTS(SELECT 1 FROM invoice_items ii WHERE ii.invoice_id=i.id)
 AND NOT EXISTS(SELECT 1 FROM invoice_items ii JOIN lots l ON l.id=ii.lot_id WHERE ii.invoice_id=i.id AND NOT l.collected)
 ) SELECT user_id::text,kind,body,key FROM candidates c WHERE NOT EXISTS(SELECT 1 FROM notifications n WHERE n.dedupe_key=c.key) LIMIT 100`)
	if e != nil {
		return
	}
	type event struct{ user, kind, body, key string }
	var events []event
	for rows.Next() {
		var v event
		if rows.Scan(&v.user, &v.kind, &v.body, &v.key) != nil {
			rows.Close()
			return
		}
		events = append(events, v)
	}
	rows.Close()
	for _, v := range events {
		tx, e := db.Begin(ctx)
		if e != nil {
			continue
		}
		if e = notify.Add(ctx, tx, v.user, v.kind, v.body, v.key); e == nil {
			e = tx.Commit(ctx)
		}
		if e != nil {
			tx.Rollback(ctx)
		}
	}
}
