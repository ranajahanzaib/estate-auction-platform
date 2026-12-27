package main

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type bucket struct {
	start time.Time
	n     int
}

var limits = struct {
	sync.Mutex
	m map[string]bucket
}{m: make(map[string]bucket)}

func limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && (strings.HasPrefix(r.URL.Path, "/auth/") || strings.HasSuffix(r.URL.Path, "/bid")) {
			host, _, _ := net.SplitHostPort(r.RemoteAddr)
			key := host + ":" + r.URL.Path
			if strings.HasSuffix(r.URL.Path, "/bid") && uid(r) != "" {
				key = "bid:" + uid(r)
			}
			max := 30
			if strings.HasPrefix(r.URL.Path, "/auth/") {
				max = 10
			}
			now := time.Now()
			limits.Lock()
			b := limits.m[key]
			if now.Sub(b.start) > time.Minute {
				b = bucket{start: now}
			}
			b.n++
			limits.m[key] = b
			if len(limits.m) > 10000 {
				for k, v := range limits.m {
					if now.Sub(v.start) > time.Minute {
						delete(limits.m, k)
					}
				}
			}
			limits.Unlock()
			if b.n > max {
				w.Header().Set("Retry-After", "60")
				fail(w, 429)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
