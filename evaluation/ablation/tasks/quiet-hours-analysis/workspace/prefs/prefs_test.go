package prefs

import (
	"testing"
	"time"
)

func TestInQuietHoursAcrossMidnight(t *testing.T) {
	tokyo := time.FixedZone("JST", 9*60*60)
	p := Preferences{QuietStart: 22 * 60, QuietEnd: 7 * 60, Location: tokyo}
	cases := []struct {
		hour, minute int
		want         bool
	}{
		{21, 59, false}, {22, 0, true}, {3, 0, true}, {6, 59, true}, {7, 0, false},
	}
	for _, c := range cases {
		at := time.Date(2026, 4, 1, c.hour, c.minute, 0, 0, tokyo)
		if got := p.InQuietHours(at); got != c.want {
			t.Errorf("%02d:%02d: got %v, want %v", c.hour, c.minute, got, c.want)
		}
	}
}

func TestQuietEndAfter(t *testing.T) {
	tokyo := time.FixedZone("JST", 9*60*60)
	p := Preferences{QuietStart: 22 * 60, QuietEnd: 7 * 60, Location: tokyo}
	at := time.Date(2026, 4, 1, 23, 30, 0, 0, tokyo)
	want := time.Date(2026, 4, 2, 7, 0, 0, 0, tokyo)
	if got := p.QuietEndAfter(at); !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
