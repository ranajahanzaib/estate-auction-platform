package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	db, e := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	go relay(ctx, db)
	for {
		deliver(ctx, db)
		invoiceNotifications(ctx, db)
		activityNotifications(ctx, db)
		reconcileFees(ctx, db)
		_, e = db.Exec(ctx, `INSERT INTO invoices(estate_id,user_id,hammer,premium,tax,currency,due_at) SELECT l.estate_id,l.winner,sum(l.price),sum(l.price)*e.premium_bps/10000,(sum(l.price)+sum(l.price)*e.premium_bps/10000)*e.tax_bps/10000,e.currency,now()+make_interval(hours=>max(e.payment_deadline_hours)) FROM lots l JOIN estates e ON e.id=l.estate_id WHERE e.state IN ('Settlement','Pickup','Disposition','Archived') AND l.state='SOLD' AND l.winner IS NOT NULL AND NOT EXISTS(SELECT 1 FROM invoices i WHERE i.estate_id=l.estate_id AND i.user_id=l.winner) GROUP BY l.estate_id,l.winner,e.premium_bps,e.tax_bps,e.currency HAVING NOT EXISTS(SELECT 1 FROM lots x WHERE x.estate_id=l.estate_id AND x.state IN ('OPEN','EXTENDED','SCHEDULED')) ON CONFLICT DO NOTHING`)
		if e != nil {
			log.Print(e)
		}
		_, e = db.Exec(ctx, `INSERT INTO invoice_items(invoice_id,lot_id,amount) SELECT i.id,l.id,l.price FROM invoices i JOIN lots l ON l.estate_id=i.estate_id AND l.winner=i.user_id WHERE l.state='SOLD' ON CONFLICT DO NOTHING`)
		if e != nil {
			log.Print(e)
		}
		time.Sleep(5 * time.Second)
	}
}
