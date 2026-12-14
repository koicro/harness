package listing

import (
	"errors"
	"testing"
)

func TestPageFirst(t *testing.T) {
	got, err := Page([]string{"a", "b", "c", "d", "e"}, 1, 2)
	if err != nil || len(got) != 2 || got[0] != "a" {
		t.Fatalf("Page 1 = %v, %v", got, err)
	}
}

func TestPageInvalid(t *testing.T) {
	if _, err := Page([]string{"a"}, 0, 2); !errors.Is(err, ErrInvalidPage) {
		t.Fatalf("Page 0 error = %v", err)
	}
}
