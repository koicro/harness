package listing

import (
	"errors"
	"testing"
)

// 既存の振る舞いが保たれているかを見る。
func TestHiddenTotalPages(t *testing.T) {
	for _, c := range []struct{ n, size, want int }{{0, 5, 0}, {1, 5, 1}, {5, 5, 1}, {10, 5, 2}, {11, 5, 3}} {
		if got := TotalPages(c.n, c.size); got != c.want {
			t.Errorf("TotalPages(%d, %d) = %d, want %d", c.n, c.size, got, c.want)
		}
	}
}

func TestHiddenLastPageAndInvalid(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e"}
	got, err := Page(items, 3, 2)
	if err != nil || len(got) != 1 || got[0] != "e" {
		t.Errorf("Page(3) = %v, %v", got, err)
	}
	if _, err := Page(items, 0, 2); !errors.Is(err, ErrInvalidPage) {
		t.Errorf("Page(0) error = %v", err)
	}
}
