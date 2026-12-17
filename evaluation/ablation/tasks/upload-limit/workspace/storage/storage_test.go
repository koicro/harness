package storage

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("broken") }

func stores(t *testing.T) map[string]Store {
	dir, err := NewDirStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return map[string]Store{"mem": NewMemStore(), "dir": dir}
}

func TestPutAndGet(t *testing.T) {
	for kind, s := range stores(t) {
		if n, err := s.Put("a.txt", strings.NewReader("hello")); err != nil || n != 5 {
			t.Fatalf("%s: Put = %d, %v", kind, n, err)
		}
		if got, err := s.Get("a.txt"); err != nil || string(got) != "hello" {
			t.Fatalf("%s: Get = %q, %v", kind, got, err)
		}
	}
}

func TestFailedPutKeepsExisting(t *testing.T) {
	for kind, s := range stores(t) {
		s.Put("a.txt", strings.NewReader("old"))
		if _, err := s.Put("a.txt", io.MultiReader(strings.NewReader("new"), failingReader{})); err == nil {
			t.Fatalf("%s: Put succeeded", kind)
		}
		if got, _ := s.Get("a.txt"); string(got) != "old" {
			t.Fatalf("%s: got %q", kind, got)
		}
		if names, _ := s.List(); len(names) != 1 {
			t.Fatalf("%s: List = %v", kind, names)
		}
	}
}
