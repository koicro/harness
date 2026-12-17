// Command notifier は通知サービスを起動する。
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"example.com/notifier/admin"
	"example.com/notifier/digest"
	"example.com/notifier/email"
	"example.com/notifier/metrics"
	"example.com/notifier/notify"
	"example.com/notifier/prefs"
	"example.com/notifier/push"
	"example.com/notifier/render"
)

// logTransport は配信事業者の代わりに送信内容をログに書く（開発用）。
type logTransport struct{}

func (logTransport) Send(ctx context.Context, token string, m push.Message) error {
	log.Printf("push %s: %s", token, m.Title)
	return nil
}

type logSender struct{}

func (logSender) SendMail(to, subject, body string) error {
	log.Printf("mail %s: %s", to, subject)
	return nil
}

type noActivity struct{}

func (noActivity) Since(time.Time) ([]digest.Activity, error) { return nil, nil }

func main() {
	store := prefs.NewMemStore()
	counters := metrics.New()
	var transport push.Transport = logTransport{}
	svc := &notify.Service{Prefs: store, Transport: transport, Deferred: &notify.DeferredQueue{},
		Retry: &notify.RetryQueue{}, Metrics: counters}
	mailer := &email.Mailer{Prefs: store, Sender: logSender{}, Templates: render.Builtin(), From: "noreply@example.com"}
	weekly := &digest.Weekly{Prefs: store, Source: noActivity{}, Mailer: mailer}
	bc := &admin.Broadcaster{Prefs: store, Notify: svc, Transport: transport}

	ctx := context.Background()
	go func() {
		for range time.Tick(time.Minute) {
			svc.FlushDeferred(ctx)
			svc.RunRetries(ctx)
		}
	}()
	go func() {
		for now := range time.Tick(7 * 24 * time.Hour) {
			if failed, err := weekly.Run(now); err != nil || failed > 0 {
				log.Printf("digest: failed=%d err=%v", failed, err)
			}
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/admin/broadcast", bc.Handler())
	mux.Handle("/metrics", counters.Handler())
	log.Fatal(http.ListenAndServe(":8080", mux))
}
