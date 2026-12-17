// Package prefs は会員ごとの通知設定を扱う。
package prefs

import (
	"errors"
	"sync"
	"time"
)

// Preferences は1人の会員の通知設定。
type Preferences struct {
	UserID string
	// QuietStart と QuietEnd は停止時間帯の開始と終了（0時からの分）。等しければ停止時間帯はない。
	QuietStart int
	QuietEnd   int
	// Location は停止時間帯を解釈するタイムゾーン。nil なら UTC。
	Location *time.Location
	// DeviceTokens はプッシュ通知を送る端末。
	DeviceTokens []string
	// Email と EmailOptIn はメール通知の宛先と受信の可否。
	Email      string
	EmailOptIn bool
	// Language は通知文面の言語（"ja", "en"）。
	Language string
}

// InQuietHours は t が停止時間帯に入っているかを返す。終了の時刻ちょうどは含まない。
func (p Preferences) InQuietHours(t time.Time) bool {
	if p.QuietStart == p.QuietEnd {
		return false
	}
	loc := p.Location
	if loc == nil {
		loc = time.UTC
	}
	local := t.In(loc)
	m := local.Hour()*60 + local.Minute()
	if p.QuietStart < p.QuietEnd {
		return p.QuietStart <= m && m < p.QuietEnd
	}
	return m >= p.QuietStart || m < p.QuietEnd
}

// QuietEndAfter は t を含む停止時間帯が終わる時刻を返す。t が停止時間帯の外なら t を返す。
func (p Preferences) QuietEndAfter(t time.Time) time.Time {
	if !p.InQuietHours(t) {
		return t
	}
	loc := p.Location
	if loc == nil {
		loc = time.UTC
	}
	local := t.In(loc)
	end := time.Date(local.Year(), local.Month(), local.Day(), p.QuietEnd/60, p.QuietEnd%60, 0, 0, loc)
	if !end.After(local) {
		end = end.AddDate(0, 0, 1)
	}
	return end
}

// ErrNotFound は設定が見つからないことを表す。
var ErrNotFound = errors.New("prefs: not found")

// Store は通知設定の保存先。
type Store interface {
	Get(userID string) (Preferences, error)
	Put(p Preferences) error
	All() ([]Preferences, error)
}

// MemStore はメモリ上の Store。
type MemStore struct {
	mu sync.Mutex
	m  map[string]Preferences
}

// NewMemStore は空の MemStore を返す。
func NewMemStore() *MemStore { return &MemStore{m: map[string]Preferences{}} }

func (s *MemStore) Get(userID string) (Preferences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.m[userID]
	if !ok {
		return Preferences{}, ErrNotFound
	}
	return p, nil
}

func (s *MemStore) Put(p Preferences) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[p.UserID] = p
	return nil
}

func (s *MemStore) All() ([]Preferences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]Preferences, 0, len(s.m))
	for _, p := range s.m {
		all = append(all, p)
	}
	return all, nil
}
