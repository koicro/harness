package board

import "testing"

func TestSearchIgnoresCase(t *testing.T) {
	got := Search(Seed(), "LOGIN")
	if len(got) == 0 || got[0].ID != 9 {
		t.Fatalf("Search(LOGIN) = %v", got)
	}
}

func TestSearchTrimsSpace(t *testing.T) {
	got := Search(Seed(), " リリースノート ")
	if len(got) != 1 || got[0].ID != 4 {
		t.Fatalf("Search = %v", got)
	}
}
