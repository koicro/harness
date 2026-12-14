// Package rank は得点の集計と順位を扱う。
package rank

import (
	"sort"
	"sync"
)

// Entry は1件の得点。
type Entry struct {
	Name  string
	Score int
}

// Collector は得点を別のゴルーチンで集める。
type Collector struct {
	mu     sync.Mutex
	scores map[string]int
}

// NewCollector は空の Collector を作る。
func NewCollector() *Collector {
	return &Collector{scores: map[string]int{}}
}

// Start は entries の集計を始める。集計は別のゴルーチンで進む。
func (c *Collector) Start(entries []Entry) {
	go func() {
		for _, e := range entries {
			c.mu.Lock()
			c.scores[e.Name] += e.Score
			c.mu.Unlock()
		}
	}()
}

// Snapshot はその時点までに集めた得点の写しを返す。
func (c *Collector) Snapshot() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int, len(c.scores))
	for name, score := range c.scores {
		out[name] = score
	}
	return out
}

// Top は得点の高い順に n 人の名前を返す。
func Top(scores map[string]int, n int) []string {
	names := make([]string, 0, len(scores))
	for name := range scores {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		return scores[names[i]] > scores[names[j]]
	})
	if n > len(names) {
		n = len(names)
	}
	return names[:n]
}
