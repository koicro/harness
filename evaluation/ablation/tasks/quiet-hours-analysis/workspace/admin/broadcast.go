// Package admin は運営向けの機能を提供する。
package admin

import (
	"context"
	"encoding/json"
	"net/http"

	"example.com/notifier/notify"
	"example.com/notifier/prefs"
	"example.com/notifier/push"
)

// Broadcaster は運営からのお知らせを全会員に配信する。
type Broadcaster struct {
	Prefs     prefs.Store
	Notify    *notify.Service
	Transport push.Transport
}

// Result は一斉配信の結果。
type Result struct {
	Users  int `json:"users"`
	Failed int `json:"failed"`
}

// Broadcast は全会員にお知らせを送る。
// 緊急のお知らせは停止時間帯でも届ける必要がある（運用規程 3.2）ので、保留せずに端末へ直接送る。
// それ以外は通常の通知と同じく notify.Service を通す。
func (b *Broadcaster) Broadcast(ctx context.Context, m push.Message, urgent bool) (Result, error) {
	all, err := b.Prefs.All()
	if err != nil {
		return Result{}, err
	}
	var r Result
	for _, p := range all {
		r.Users++
		if urgent {
			for _, token := range p.DeviceTokens {
				if err := b.Transport.Send(ctx, token, m); err != nil {
					r.Failed++
				}
			}
			continue
		}
		if err := b.Notify.Send(ctx, p.UserID, m); err != nil {
			r.Failed++
		}
	}
	return r, nil
}

type broadcastRequest struct {
	Title  string `json:"title"`
	Body   string `json:"body"`
	Urgent bool   `json:"urgent"`
}

// Handler は POST /admin/broadcast を受け付ける。
func (b *Broadcaster) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req broadcastRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		res, err := b.Broadcast(r.Context(), push.Message{Title: req.Title, Body: req.Body}, req.Urgent)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
}
