package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	"example.com/notify/notify"
)

// dialGateway は送信サービスに接続する。本番の実装は別のモジュールが差し込む。
func dialGateway(url string) (notify.Gateway, error) {
	if url == "" {
		return nil, errors.New("GATEWAY_URL is not set")
	}
	return unavailable{}, nil
}

type unavailable struct{}

func (unavailable) Send(ctx context.Context, to, body string) error {
	return errors.New("gateway client is not linked in this build")
}

// loadBatch は上流のシステムが書き出した通知の一覧を読む。
func loadBatch(path string) ([]notify.Message, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var batch []notify.Message
	return batch, json.Unmarshal(data, &batch)
}
