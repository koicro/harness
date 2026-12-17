// Command worker はジョブキューのジョブを処理する。本番では2台動かす。
package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"example.com/onboarding/jobqueue"
	"example.com/onboarding/onboarding"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	svc := &onboarding.Service{} // 各クライアントは設定から作る（省略）
	w := &jobqueue.Worker{
		Store:    &jobqueue.SQLStore{DB: db},
		Handlers: map[string]jobqueue.Handler{onboarding.Kind: svc.Handle},
		ID:       hostname(),
	}
	ctx := context.Background()
	for {
		ok, err := w.RunOnce(ctx)
		if err != nil {
			log.Print(err)
		}
		if !ok {
			time.Sleep(time.Second)
		}
	}
}

func hostname() string {
	h, err := os.Hostname()
	if err != nil {
		return "worker"
	}
	return h
}
