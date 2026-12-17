package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/files/storage"
	"example.com/files/upload"
)

func TestPutAndGet(t *testing.T) {
	h := New(upload.New(storage.NewMemStore()))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/files/a.txt", strings.NewReader("hi")))
	if rec.Code != http.StatusCreated {
		t.Fatalf("PUT status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/files/a.txt", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "hi" {
		t.Fatalf("GET = %d %q", rec.Code, rec.Body.String())
	}
}

func TestPutInvalidName(t *testing.T) {
	h := New(upload.New(storage.NewMemStore()))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/files/.env", strings.NewReader("x")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}
