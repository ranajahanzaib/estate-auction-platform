package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDatabaseAuction(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to an isolated PostgreSQL database")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := db.Exec(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	exec("CREATE SCHEMA " + schema)
	defer db.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		t.Fatal(e)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	test, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer test.Close()
	files, e := filepath.Glob("../../../database/migrations/*.sql")
	if e != nil || len(files) == 0 {
		t.Fatal("missing migrations")
	}
	for _, file := range files {
		sql, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = test.Exec(ctx, string(sql)); e != nil {
			t.Fatal(e)
		}
	}

	var org, estate, lot string
	test.QueryRow(ctx, "INSERT INTO organizations(name) VALUES('test') RETURNING id::text").Scan(&org)
	if e = test.QueryRow(ctx, "INSERT INTO estates(organization_id,slug,title,state) VALUES($1,'test','test','Live') RETURNING id::text", org).Scan(&estate); e != nil {
		t.Fatal(e)
	}
	if e = test.QueryRow(ctx, "INSERT INTO lots(estate_id,number,title,opening,increment,state,deadline) VALUES($1,1,'test',1000,100,'OPEN',now()+interval '5 seconds') RETURNING id::text", estate).Scan(&lot); e != nil {
		t.Fatal(e)
	}
	var users []string
	for i := 0; i < 2; i++ {
		var id string
		if e = test.QueryRow(ctx, "INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id::text", fmt.Sprintf("%d@test", i)).Scan(&id); e != nil {
			t.Fatal(e)
		}
		users = append(users, id)
		if _, e = test.Exec(ctx, "INSERT INTO bidder_registrations VALUES($1,$2,true,$3)", estate, id, i+1); e != nil {
			t.Fatal(e)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := range users {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs <- Bid(ctx, test, lot, users[i], fmt.Sprintf("request-%d", i), int64(2000+i*1000))
		}(i)
	}
	wg.Wait()
	close(errs)
	accepted := 0
	for e := range errs {
		if e == nil {
			accepted++
		}
	}
	if accepted == 0 {
		t.Fatal("no bids accepted")
	}
	var deadline time.Time
	if e = test.QueryRow(ctx, "SELECT deadline FROM lots WHERE id=$1", lot).Scan(&deadline); e != nil || time.Until(deadline) < 10*time.Second {
		t.Fatal("soft close not extended", e)
	}
	if _, e = test.Exec(ctx, "UPDATE lots SET deadline=now()-interval '1 second' WHERE id=$1", lot); e != nil {
		t.Fatal(e)
	}
	if e = Bid(ctx, test, lot, users[0], "late-request", 10000); e == nil {
		t.Fatal("late bid accepted")
	}
	if e = Tick(ctx, test); e != nil {
		t.Fatal(e)
	}
	var state string
	test.QueryRow(ctx, "SELECT state FROM lots WHERE id=$1", lot).Scan(&state)
	if state != "SOLD" {
		t.Fatal(state)
	}
	// Concurrent progression fills configured slots and leaves remaining lots queued.
	if _, e = test.Exec(ctx, "UPDATE estates SET auction_mode='concurrent',concurrent_lots=2 WHERE id=$1", estate); e != nil {
		t.Fatal(e)
	}
	if _, e = test.Exec(ctx, "INSERT INTO lots(estate_id,number,title,opening,increment) VALUES($1,2,'second',100,10),($1,3,'third',100,10),($1,4,'fourth',100,10)", estate); e != nil {
		t.Fatal(e)
	}
	if e = Advance(ctx, test); e != nil {
		t.Fatal(e)
	}
	var active, queued int
	if e = test.QueryRow(ctx, "SELECT count(*) FILTER(WHERE state='OPEN'),count(*) FILTER(WHERE state='DRAFT') FROM lots WHERE estate_id=$1", estate).Scan(&active, &queued); e != nil || active != 2 || queued != 1 {
		t.Fatalf("active=%d queued=%d err=%v", active, queued, e)
	}
	if _, e = test.Exec(ctx, "UPDATE lots SET deadline=now()-interval '1 second' WHERE estate_id=$1 AND state='OPEN'", estate); e != nil {
		t.Fatal(e)
	}
	if e = Tick(ctx, test); e != nil {
		t.Fatal(e)
	}
	if _, e = test.Exec(ctx, "UPDATE estates SET auction_mode='manual' WHERE id=$1", estate); e != nil {
		t.Fatal(e)
	}
	if e = Advance(ctx, test); e != nil {
		t.Fatal(e)
	}
	if e = test.QueryRow(ctx, "SELECT count(*) FROM lots WHERE estate_id=$1 AND state='OPEN'", estate).Scan(&active); e != nil || active != 0 {
		t.Fatalf("manual opened %d: %v", active, e)
	}

}
