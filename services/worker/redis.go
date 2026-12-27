package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func relay(ctx context.Context, db *pgxpool.Pool) {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		return
	}
	opts, e := redis.ParseURL(url)
	if e != nil {
		slog.Error("invalid Redis configuration")
		return
	}
	client := redis.NewClient(opts)
	defer client.Close()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			publishBatch(ctx, db, client)
		}
	}
}
func publishBatch(ctx context.Context, db *pgxpool.Pool, client *redis.Client) {
	tx, e := db.Begin(ctx)
	if e != nil {
		return
	}
	defer tx.Rollback(ctx)
	rows, e := tx.Query(ctx, `SELECT seq,estate_id::text FROM outbox_events WHERE published_at IS NULL ORDER BY seq LIMIT 100 FOR UPDATE SKIP LOCKED`)
	if e != nil {
		return
	}
	type event struct {
		seq    int64
		estate string
	}
	var events []event
	for rows.Next() {
		var v event
		if rows.Scan(&v.seq, &v.estate) != nil {
			rows.Close()
			return
		}
		events = append(events, v)
	}
	rows.Close()
	if rows.Err() != nil {
		return
	}
	for _, v := range events {
		if client.Publish(ctx, "lotnight:events", v.estate).Err() != nil {
			return
		}
		if _, e = tx.Exec(ctx, "UPDATE outbox_events SET published_at=now() WHERE seq=$1", v.seq); e != nil {
			return
		}
	}
	tx.Commit(ctx)
}
