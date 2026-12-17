// Command server はファイルの HTTP API を起動する。
package main

import (
	"log"
	"net/http"

	"example.com/files/config"
	"example.com/files/server"
	"example.com/files/storage"
	"example.com/files/upload"
)

func main() {
	cfg := config.Load()
	store, err := storage.NewDirStore(cfg.StorageDir)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr:        cfg.Addr,
		Handler:     server.New(upload.New(store)),
		ReadTimeout: cfg.ReadTimeout,
	}
	log.Fatal(srv.ListenAndServe())
}
