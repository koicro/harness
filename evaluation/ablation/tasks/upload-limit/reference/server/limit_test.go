package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/files/storage"
	"example.com/files/upload"
)

func TestPutTooLarge(t *testing.T) {
	h := New(upload.New(storage.NewMemStore()))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/files/big.bin", bytes.NewReader(make([]byte, upload.MaxSize+1))))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d", rec.Code)
	}
}
