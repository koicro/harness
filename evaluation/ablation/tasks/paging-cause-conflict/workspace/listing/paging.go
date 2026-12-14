// Package listing は一覧のページ送りを扱う。
package listing

import "errors"

var (
	// ErrInvalidPage は 0 以下のページ番号を表す。
	ErrInvalidPage = errors.New("invalid page")
	// ErrOutOfRange はページ番号が範囲外であることを表す。
	ErrOutOfRange = errors.New("page out of range")
)

// TotalPages は n 件を1ページ size 件で分けたときのページ数を返す。0 件なら 0。
// 一覧画面の「全 N ページ」の表示にも使う。
func TotalPages(n, size int) int {
	return (n + size - 1) / size
}

func checkRange(page, total int) error {
	if page > total {
		return ErrOutOfRange
	}
	return nil
}

// Page は items の page 番目（1始まり）のページを返す。
// 0 以下のページ番号は ErrInvalidPage。最終ページより後のページは空のスライスを返す。
func Page(items []string, page, size int) ([]string, error) {
	if page <= 0 {
		return nil, ErrInvalidPage
	}
	if err := checkRange(page, TotalPages(len(items), size)); err != nil {
		return nil, err
	}
	start := (page - 1) * size
	if start >= len(items) {
		return []string{}, nil
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], nil
}
