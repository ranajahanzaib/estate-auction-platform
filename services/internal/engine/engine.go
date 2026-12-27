package engine

import (
	"context"
	"errors"
	"fmt"
	"lotnight/internal/notify"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrConflict = errors.New("bid rejected: eligibility, state, deadline or amount invalid")

func Price(open, increment int64, offers []int64) int64 {
	if len(offers) == 0 {
		return 0
	}
	if len(offers) == 1 {
		return open
	}
	p := offers[1] + increment
	if p > offers[0] {
		p = offers[0]
	}
	if p < open {
		return open
	}
	return p
}
func Bid(ctx context.Context, db *pgxpool.Pool, lot, user, key string, maximum int64) error {
	if maximum <= 0 || maximum > 100000000000 || len(key) < 8 || len(key) > 128 {
		return ErrConflict
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var estate, state string
	var opening, inc, price, reserve int64
	var valid bool
	err = tx.QueryRow(ctx, `SELECT estate_id::text,state,opening,increment,price,reserve,deadline>clock_timestamp() FROM lots WHERE id=$1 FOR UPDATE`, lot).Scan(&estate, &state, &opening, &inc, &price, &reserve, &valid)
	if err != nil {
		return ErrConflict
	}
	var previousWinner *string
	if err = tx.QueryRow(ctx, "SELECT winner::text FROM lots WHERE id=$1", lot).Scan(&previousWinner); err != nil {
		return err
	}
	var previousLot string
	var previousAmount int64
	err = tx.QueryRow(ctx, `SELECT lot_id::text,amount FROM bids WHERE user_id=$1 AND request_key=$2`, user, key).Scan(&previousLot, &previousAmount)
	if err == nil {
		if previousLot == lot && previousAmount == maximum {
			return nil
		}
		return ErrConflict
	}
	var eligible bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM bidder_registrations r JOIN users u ON u.id=r.user_id WHERE r.estate_id=$1 AND r.user_id=$2 AND r.approved AND NOT u.suspended)`, estate, user).Scan(&eligible)
	if err != nil {
		return ErrConflict
	}
	err = tx.QueryRow(ctx, `SELECT deadline>clock_timestamp() FROM lots WHERE id=$1`, lot).Scan(&valid)
	if err != nil {
		return ErrConflict
	}
	min := opening
	if price > 0 {
		min = price + inc
	}
	if err != nil || !eligible || !valid || (state != "OPEN" && state != "EXTENDED") || maximum < min {
		return ErrConflict
	}
	var prior int64
	err = tx.QueryRow(ctx, "SELECT coalesce((SELECT maximum FROM proxy_bids WHERE lot_id=$1 AND user_id=$2),0)", lot, user).Scan(&prior)
	if err != nil || maximum <= prior {
		return ErrConflict
	}
	_, err = tx.Exec(ctx, `INSERT INTO proxy_bids(lot_id,user_id,maximum) VALUES($1,$2,$3) ON CONFLICT(lot_id,user_id) DO UPDATE SET maximum=EXCLUDED.maximum,created_at=clock_timestamp() WHERE proxy_bids.maximum<EXCLUDED.maximum`, lot, user, maximum)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT user_id::text,maximum FROM proxy_bids WHERE lot_id=$1 ORDER BY maximum DESC,created_at,user_id`, lot)
	if err != nil {
		return err
	}
	var ids []string
	var amounts []int64
	for rows.Next() {
		var id string
		var a int64
		if err = rows.Scan(&id, &a); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
		amounts = append(amounts, a)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	if len(ids) == 0 {
		return ErrConflict
	}
	p := Price(opening, inc, amounts)
	if amounts[0] >= reserve && p < reserve {
		p = reserve
	}
	_, err = tx.Exec(ctx, `INSERT INTO bids(lot_id,user_id,amount,request_key) VALUES($1,$2,$3,$4)`, lot, user, maximum, key)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE lots SET price=$2,winner=$3,state=CASE WHEN deadline-clock_timestamp()<=make_interval(secs=>(SELECT soft_window FROM estates WHERE id=lots.estate_id)) THEN 'EXTENDED' ELSE state END,deadline=CASE WHEN deadline-clock_timestamp()<=make_interval(secs=>(SELECT soft_window FROM estates WHERE id=lots.estate_id)) THEN clock_timestamp()+make_interval(secs=>(SELECT extension_seconds FROM estates WHERE id=lots.estate_id)) ELSE deadline END WHERE id=$1`, lot, p, ids[0])
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox_events(estate_id,kind,payload) VALUES($1,'lot.updated',jsonb_build_object('lotId',$2::text,'price',$3::bigint))`, estate, lot, p)
	if err != nil {
		return err
	}
	if previousWinner != nil && *previousWinner != ids[0] {
		if err = notify.Add(ctx, tx, *previousWinner, "outbid", "You have been outbid on a lot.", "outbid:"+key+":"+*previousWinner); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func Tick(ctx context.Context, db *pgxpool.Pool) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id::text,estate_id::text FROM lots WHERE state IN ('OPEN','EXTENDED') AND deadline<=clock_timestamp() FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return err
	}
	type item struct{ id, estate string }
	var items []item
	for rows.Next() {
		var i item
		if err = rows.Scan(&i.id, &i.estate); err != nil {
			rows.Close()
			return err
		}
		items = append(items, i)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].id < items[j].id })
	for _, i := range items {
		_, err = tx.Exec(ctx, `UPDATE lots SET state=CASE WHEN winner IS NOT NULL AND price>=reserve THEN 'SOLD' ELSE 'UNSOLD' END WHERE id=$1`, i.id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO outbox_events(estate_id,kind,payload) VALUES($1,'lot.closed',jsonb_build_object('lotId',$2::text))`, i.estate, i.id)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// Advance serializes progression on each estate and opens the configured number of lots.
func Advance(ctx context.Context, db *pgxpool.Pool) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `WITH started AS (UPDATE estates SET state='Live' WHERE state='Scheduled' AND starts_at<=clock_timestamp() AND auction_mode<>'preview' RETURNING id) INSERT INTO outbox_events(estate_id,kind,payload) SELECT id,'auction.started','{}'::jsonb FROM started`)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id::text,auction_mode,concurrent_lots,stagger_seconds,duration_seconds FROM estates WHERE state='Live' AND NOT paused AND auction_mode<>'preview' FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return err
	}
	type sale struct {
		id, mode                 string
		slots, stagger, duration int
	}
	var sales []sale
	for rows.Next() {
		var v sale
		if err = rows.Scan(&v.id, &v.mode, &v.slots, &v.stagger, &v.duration); err != nil {
			rows.Close()
			return err
		}
		sales = append(sales, v)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, v := range sales {
		var active, waiting int
		err = tx.QueryRow(ctx, `SELECT count(*) FILTER(WHERE state IN ('OPEN','EXTENDED')),count(*) FILTER(WHERE state IN ('DRAFT','SCHEDULED')) FROM lots WHERE estate_id=$1`, v.id).Scan(&active, &waiting)
		if err != nil {
			return err
		}
		if waiting == 0 && active == 0 {
			if _, err = tx.Exec(ctx, "UPDATE estates SET state='Settlement' WHERE id=$1", v.id); err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, "INSERT INTO outbox_events(estate_id,kind,payload) VALUES($1,'auction.completed','{}')", v.id); err != nil {
				return err
			}
			continue
		}
		if v.mode == "manual" {
			continue
		}
		slots := 1
		if v.mode == "concurrent" || v.mode == "staggered" {
			slots = v.slots
		}
		for n := active; n < slots && n-active < waiting; n++ {
			duration := v.duration
			if v.mode == "staggered" {
				duration += n * v.stagger
			}
			var lot string
			err = tx.QueryRow(ctx, `UPDATE lots SET state='OPEN',deadline=clock_timestamp()+make_interval(secs=>$2) WHERE id=(SELECT id FROM lots WHERE estate_id=$1 AND state IN ('DRAFT','SCHEDULED') ORDER BY number LIMIT 1) RETURNING id::text`, v.id, duration).Scan(&lot)
			if err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, `INSERT INTO outbox_events(estate_id,kind,payload) VALUES($1,'lot.opened',jsonb_build_object('lotId',$2::text))`, v.id, lot); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}
func Run(ctx context.Context, db *pgxpool.Pool) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := Tick(ctx, db); err != nil {
				fmt.Println("auction tick:", err)
			} else if err := Advance(ctx, db); err != nil {
				fmt.Println("auction advance:", err)
			}
		}
	}
}
