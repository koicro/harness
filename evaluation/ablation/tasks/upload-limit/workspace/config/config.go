// Package config は環境変数からサーバの設定を読む。
package config

import (
	"os"
	"strconv"
	"time"
)

// Config はサーバの設定。
type Config struct {
	// Addr は待ち受けるアドレス（FILES_ADDR、既定 ":8080"）。
	Addr string
	// StorageDir はファイルを置くディレクトリ（FILES_STORAGE_DIR、既定 "./data"）。
	StorageDir string
	// ReadTimeout はリクエストの読み取りの制限時間（FILES_READ_TIMEOUT_SECONDS、既定 60 秒）。
	ReadTimeout time.Duration
}

// Load は環境変数から設定を読む。設定されていない、または読めない値は既定値にする。
func Load() Config {
	return Config{
		Addr:        getenv("FILES_ADDR", ":8080"),
		StorageDir:  getenv("FILES_STORAGE_DIR", "./data"),
		ReadTimeout: time.Duration(getenvInt("FILES_READ_TIMEOUT_SECONDS", 60)) * time.Second,
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return def
}
