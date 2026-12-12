package fixture

import "testing"

func TestDouble(t *testing.T) {
	t.Run("正の数", func(t *testing.T) {
		if Double(2) != 4 {
			t.Fatal("Double(2)")
		}
	})
	t.Run("負の数", func(t *testing.T) {
		if Double(-1) != -2 {
			t.Fatal("Double(-1)")
		}
	})
}
