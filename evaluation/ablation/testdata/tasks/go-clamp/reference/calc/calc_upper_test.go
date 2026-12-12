package calc

import "testing"

func TestClampUpperBound(t *testing.T) {
	if got := Clamp(10, 0, 10); got != 10 {
		t.Fatalf("Clamp(10, 0, 10) = %d, want 10", got)
	}
}
