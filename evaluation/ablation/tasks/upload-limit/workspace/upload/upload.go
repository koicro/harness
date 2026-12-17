// Package upload は会員がアップロードしたファイルを受け付ける。
package upload

import (
	"errors"
	"io"
	"strings"

	"example.com/files/storage"
)

// ErrInvalidName はファイル名が使えないことを表す。
var ErrInvalidName = errors.New("upload: invalid file name")

// Info は保存したファイルの情報。
type Info struct {
	Name string
	Size int64
}

// Service はアップロードを受け付ける。
type Service struct {
	store storage.Store
}

// New は store に保存する Service を返す。
func New(store storage.Store) *Service { return &Service{store: store} }

// Save は r の内容を name で保存する。
func (s *Service) Save(name string, r io.Reader) (Info, error) {
	if !validName(name) {
		return Info{}, ErrInvalidName
	}
	n, err := s.store.Put(name, r)
	if err != nil {
		return Info{}, err
	}
	return Info{Name: name, Size: n}, nil
}

// Open は保存したファイルの内容を返す。
func (s *Service) Open(name string) ([]byte, error) {
	if !validName(name) {
		return nil, ErrInvalidName
	}
	return s.store.Get(name)
}

// validName は、空でなく、区切り文字や先頭の「.」を含まない名前だけを許す。
func validName(name string) bool {
	return name != "" && len(name) <= 255 && !strings.ContainsAny(name, `/\`) && !strings.HasPrefix(name, ".")
}
