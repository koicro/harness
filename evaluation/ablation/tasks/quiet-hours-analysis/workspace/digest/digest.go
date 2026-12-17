// Package digest は週に1回のまとめメールを作って送る。
package digest

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/notifier/email"
	"example.com/notifier/prefs"
)

// Activity は会員に関係する出来事1件。
type Activity struct {
	UserID string
	Kind   string // "comment", "like", "follow"
	At     time.Time
}

// Source は期間内の出来事を返す。
type Source interface {
	Since(t time.Time) ([]Activity, error)
}

// Weekly はまとめメールを作る。
type Weekly struct {
	Prefs  prefs.Store
	Source Source
	Mailer *email.Mailer
}

// Run は直近7日の出来事を会員ごとに数えて、まとめメールを送る。送れなかった会員の数を返す。
func (w *Weekly) Run(now time.Time) (int, error) {
	acts, err := w.Source.Since(now.AddDate(0, 0, -7))
	if err != nil {
		return 0, err
	}
	counts := map[string]map[string]int{}
	for _, a := range acts {
		if counts[a.UserID] == nil {
			counts[a.UserID] = map[string]int{}
		}
		counts[a.UserID][a.Kind]++
	}
	failed := 0
	for userID, byKind := range counts {
		if err := w.Mailer.Send(userID, "digest", map[string]string{"Summary": summarize(byKind)}); err != nil {
			failed++
		}
	}
	return failed, nil
}

func summarize(byKind map[string]int) string {
	kinds := make([]string, 0, len(byKind))
	for k := range byKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	parts := make([]string, len(kinds))
	for i, k := range kinds {
		parts[i] = fmt.Sprintf("%s: %d", k, byKind[k])
	}
	return strings.Join(parts, ", ")
}
