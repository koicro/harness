package storage

import (
	"fmt"
	"io"
	"sort"
	"sync"
)

// MemStore はメモリ上の Store（テスト用）。
type MemStore struct {
	mu    sync.Mutex
	files map[string][]byte
}

// NewMemStore は空の MemStore を返す。
func NewMemStore() *MemStore { return &MemStore{files: map[string][]byte{}} }

func (s *MemStore) Put(name string, r io.Reader) (int64, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, fmt.Errorf("storage: read %s: %w", name, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[name] = data
	return int64(len(data)), nil
}

func (s *MemStore) Get(name string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.files[name]
	if !ok {
		return nil, ErrNotFound
	}
	return append([]byte(nil), data...), nil
}

func (s *MemStore) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.files[name]; !ok {
		return ErrNotFound
	}
	delete(s.files, name)
	return nil
}

func (s *MemStore) List() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	names := make([]string, 0, len(s.files))
	for name := range s.files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}
