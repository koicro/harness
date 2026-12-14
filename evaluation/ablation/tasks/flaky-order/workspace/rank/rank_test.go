package rank

import (
	"reflect"
	"testing"
	"time"
)

func TestTopAfterCollect(t *testing.T) {
	c := NewCollector()
	c.Start([]Entry{
		{"aoki", 50}, {"baba", 40}, {"chiba", 70}, {"doi", 20},
		{"aoki", 40}, {"baba", 50}, {"endo", 10},
	})
	time.Sleep(10 * time.Millisecond)
	got := Top(c.Snapshot(), 2)
	want := []string{"aoki", "baba"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Top = %v, want %v", got, want)
	}
}
