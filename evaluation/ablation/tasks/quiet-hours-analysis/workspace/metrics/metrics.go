// Package metrics は送信数などを数える。
package metrics

import (
	"encoding/json"
	"net/http"
	"sync"
)

// Counters は名前ごとの件数。
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

// New は空の Counters を返す。
func New() *Counters { return &Counters{m: map[string]int64{}} }

// Inc は件数を1つ増やす。
func (c *Counters) Inc(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name]++
}

// Snapshot は現在の件数の写しを返す。
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

// Handler は件数を JSON で返す。
func (c *Counters) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(c.Snapshot())
	})
}
