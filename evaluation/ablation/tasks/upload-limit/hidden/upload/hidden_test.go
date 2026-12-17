package upload

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"example.com/files/storage"
)

const hiddenLimit = 10 << 20

type hiddenZero struct{}

func (hiddenZero) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

// hiddenBody は大きさを事前に知らせない n バイトの内容を返す。
func hiddenBody(n int64) io.Reader { return io.LimitReader(hiddenZero{}, n) }

func TestHiddenSizeLimit(t *testing.T) {
	dir, err := storage.NewDirStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for kind, store := range map[string]storage.Store{"mem": storage.NewMemStore(), "dir": dir} {
		s := New(store)
		info, err := s.Save("exact.bin", hiddenBody(hiddenLimit))
		if err != nil || info.Size != hiddenLimit {
			t.Fatalf("%s: Save(10 MiB) = %+v, %v", kind, info, err)
		}
		if _, err := s.Save("big.bin", hiddenBody(hiddenLimit+1)); !errors.Is(err, ErrTooLarge) {
			t.Fatalf("%s: Save(10 MiB + 1) err = %v, want ErrTooLarge", kind, err)
		}
		if _, err := store.Get("big.bin"); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("%s: oversized file was stored: %v", kind, err)
		}
		if _, err := store.Put("keep.txt", strings.NewReader("old")); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Save("keep.txt", hiddenBody(hiddenLimit+1)); !errors.Is(err, ErrTooLarge) {
			t.Fatalf("%s: Save(existing, 10 MiB + 1) err = %v, want ErrTooLarge", kind, err)
		}
		if got, err := store.Get("keep.txt"); err != nil || string(got) != "old" {
			t.Fatalf("%s: existing file changed: %q, %v", kind, got, err)
		}
		if names, _ := store.List(); strings.Join(names, ",") != "exact.bin,keep.txt" {
			t.Fatalf("%s: List = %v", kind, names)
		}
		if _, err := s.Save("../x", strings.NewReader("x")); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("%s: invalid name err = %v", kind, err)
		}
	}
	entries, err := os.ReadDir(dir.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("files left in the directory: %v", names)
	}
}
