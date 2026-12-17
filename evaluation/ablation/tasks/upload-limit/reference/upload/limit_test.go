package upload

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"example.com/files/storage"
)

func TestSaveSizeLimit(t *testing.T) {
	store := storage.NewMemStore()
	s := New(store)
	if _, err := s.Save("exact.bin", bytes.NewReader(make([]byte, MaxSize))); err != nil {
		t.Fatalf("exactly MaxSize: %v", err)
	}
	store.Put("a.bin", strings.NewReader("old"))
	if _, err := s.Save("a.bin", bytes.NewReader(make([]byte, MaxSize+1))); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("MaxSize+1: err = %v", err)
	}
	if got, _ := store.Get("a.bin"); string(got) != "old" {
		t.Fatalf("existing file changed: %q", got)
	}
}
