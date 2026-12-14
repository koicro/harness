// Command nightly は夜間の一括送信を行う。スケジューラから毎晩起動される。
package main

import (
	"context"
	"log"
	"os"

	"example.com/notify/notify"
)

func main() {
	gw, err := dialGateway(os.Getenv("GATEWAY_URL"))
	if err != nil {
		log.Fatal(err)
	}
	batch, err := loadBatch(os.Getenv("BATCH_FILE"))
	if err != nil {
		log.Fatal(err)
	}
	sender := notify.NewSender(gw, 2)
	if err := sender.SendAll(context.Background(), batch); err != nil {
		log.Fatalf("send failed: %v", err)
	}
}
