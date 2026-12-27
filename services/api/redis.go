package main

import (
	"context"
	"log/slog"
	"os"
	"sync"

	"github.com/redis/go-redis/v9"
)

type eventHub struct {
	mu        sync.Mutex
	listeners map[string]map[chan struct{}]struct{}
}

var hub = eventHub{listeners: make(map[string]map[chan struct{}]struct{})}

func (h *eventHub) subscribe(estate string) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	if h.listeners[estate] == nil {
		h.listeners[estate] = make(map[chan struct{}]struct{})
	}
	h.listeners[estate][ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.listeners[estate], ch)
		if len(h.listeners[estate]) == 0 {
			delete(h.listeners, estate)
		}
		h.mu.Unlock()
	}
}
func (h *eventHub) notify(estate string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.listeners[estate] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}
func startRedis(ctx context.Context) func() {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		return func() {}
	}
	opts, e := redis.ParseURL(url)
	if e != nil {
		slog.Error("invalid Redis configuration")
		return func() {}
	}
	client := redis.NewClient(opts)
	sub := client.Subscribe(ctx, "lotnight:events")
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-sub.Channel():
				if !ok {
					return
				}
				hub.notify(msg.Payload)
			}
		}
	}()
	return func() { sub.Close(); client.Close() }
}
