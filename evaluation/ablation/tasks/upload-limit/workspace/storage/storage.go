// Package storage はファイルの保存先を扱う。
package storage

import (
	"errors"
	"io"
)

// ErrNotFound はファイルがないことを表す。
var ErrNotFound = errors.New("storage: not found")

// Store はファイルの保存先。
type Store interface {
	// Put は r を最後まで読んで name に保存し、書いたバイト数を返す。
	// r の読み取りが失敗したときは何も保存せず、同じ name の既存のファイルも変えない。
	Put(name string, r io.Reader) (int64, error)
	// Get は name の内容を返す。
	Get(name string) ([]byte, error)
	// Delete は name を消す。
	Delete(name string) error
	// List は保存されている名前を名前順に返す。
	List() ([]string, error)
}
