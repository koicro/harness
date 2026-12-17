// Package server はファイルの HTTP API を提供する。
package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"example.com/files/storage"
	"example.com/files/upload"
)

// New は PUT /files/{name} と GET /files/{name} を受け付ける http.Handler を返す。
func New(svc *upload.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /files/{name}", func(w http.ResponseWriter, r *http.Request) {
		info, err := svc.Save(r.PathValue("name"), r.Body)
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{"name": info.Name, "size": info.Size})
	})
	mux.HandleFunc("GET /files/{name}", func(w http.ResponseWriter, r *http.Request) {
		data, err := svc.Open(r.PathValue("name"))
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(data)
	})
	return mux
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, upload.ErrTooLarge):
		http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
	case errors.Is(err, upload.ErrInvalidName):
		http.Error(w, "invalid file name", http.StatusBadRequest)
	case errors.Is(err, storage.ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
