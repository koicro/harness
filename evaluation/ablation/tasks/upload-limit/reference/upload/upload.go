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

// MaxSize はアップロードできるファイルの大きさの上限（バイト）。ちょうど MaxSize は受け付ける。
const MaxSize = 10 << 20

// ErrTooLarge はファイルが MaxSize を超えていることを表す。
var ErrTooLarge = errors.New("upload: file too large")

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

// Save は r の内容を name で保存する。MaxSize を超えたら保存せず ErrTooLarge を返す。
// 読み取りの失敗では Store が何も保存しないので、同じ名前の既存のファイルは残る。
func (s *Service) Save(name string, r io.Reader) (Info, error) {
	if !validName(name) {
		return Info{}, ErrInvalidName
	}
	n, err := s.store.Put(name, &capped{r: r, left: MaxSize})
	if errors.Is(err, ErrTooLarge) {
		return Info{}, ErrTooLarge
	}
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

// capped は left バイトを超えて読んだら ErrTooLarge を返す。
type capped struct {
	r    io.Reader
	left int64
}

func (c *capped) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.left -= int64(n)
	if c.left < 0 {
		return n, ErrTooLarge
	}
	return n, err
}
