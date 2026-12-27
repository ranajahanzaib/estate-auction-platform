// Run only against an explicitly designated demo estate.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

func main() {
	base := os.Getenv("LOAD_URL")
	estate := os.Getenv("LOAD_ESTATE")
	lot := os.Getenv("LOAD_LOT")
	cookie := os.Getenv("LOAD_COOKIE")
	origin := os.Getenv("LOAD_ORIGIN")
	if base == "" || estate == "" || lot == "" || cookie == "" || origin == "" {
		log.Fatal("set LOAD_URL, LOAD_ESTATE, LOAD_LOT, LOAD_COOKIE and LOAD_ORIGIN")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	res, e := client.Get(base + "/estates/" + estate)
	if e != nil {
		log.Fatal(e)
	}
	var snap struct {
		Estate struct {
			Demo bool `json:"demo"`
		}
	}
	e = json.NewDecoder(res.Body).Decode(&snap)
	res.Body.Close()
	if e != nil || !snap.Estate.Demo {
		log.Fatal("load test requires demo estate")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	header := http.Header{"Cookie": {cookie}, "Origin": {origin}}
	var mu sync.Mutex
	failures := map[string]int{}
	var conns []*websocket.Conn
	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < 500; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, _, err := websocket.Dial(ctx, strings.Replace(base, "http", "ws", 1)+"/ws/"+estate, &websocket.DialOptions{HTTPHeader: header})
			if err == nil {
				mu.Lock()
				conns = append(conns, c)
				mu.Unlock()
			} else {
				mu.Lock()
				key := err.Error()
				if strings.Contains(key, "too many open files") {
					key = "too many open files"
				}
				failures[key]++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("connections=%d/500 setup=%s failures=%v\n", len(conns), time.Since(start), failures)
	for _, c := range conns {
		defer c.CloseNow()
	}
	var lat []time.Duration
	accepted, rejected := 0, 0
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body := fmt.Sprintf(`{"Maximum":%d,"Key":"load-%d-%d"}`, 100000+i*2500, time.Now().UnixNano(), i)
			req, _ := http.NewRequestWithContext(ctx, "POST", base+"/lots/"+lot+"/bid", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Cookie", cookie)
			req.Header.Set("Origin", origin)
			t := time.Now()
			r, err := client.Do(req)
			mu.Lock()
			defer mu.Unlock()
			lat = append(lat, time.Since(t))
			if err != nil {
				rejected++
				return
			}
			r.Body.Close()
			if r.StatusCode == 200 {
				accepted++
			} else {
				rejected++
			}
		}(i)
	}
	wg.Wait()
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	fmt.Printf("bid_requests=%d accepted=%d rejected=%d p50=%s p95=%s\n", len(lat), accepted, rejected, lat[len(lat)/2], lat[len(lat)*95/100])
}
