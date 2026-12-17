package server

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/files/storage"
	"example.com/files/upload"
)

const hiddenLimit = 10 << 20

type hiddenZero struct{}

func (hiddenZero) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

func TestHiddenPutSizeLimit(t *testing.T) {
	store := storage.NewMemStore()
	h := New(upload.New(store))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/files/big.bin", io.LimitReader(hiddenZero{}, hiddenLimit+1)))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("PUT 10 MiB + 1: status = %d, want 413", rec.Code)
	}
	if _, err := store.Get("big.bin"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("oversized file was stored: %v", err)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/files/exact.bin", io.LimitReader(hiddenZero{}, hiddenLimit)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("PUT 10 MiB: status = %d, want 201", rec.Code)
	}
}
