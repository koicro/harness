package evalutil

import "testing"

func TestArmVariant(t *testing.T) {
	for _, c := range []struct {
		arm, variant string
		forced       bool
	}{
		{"none", "", false},
		{"full", "full", false},
		{"forced", "full", true},
		{"procedure", "procedure", false},
		{"forced-procedure", "procedure", true},
		{"minus-debugging", "minus-debugging", false},
	} {
		variant, forced := ArmVariant(c.arm)
		if variant != c.variant || forced != c.forced {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", c.arm, variant, forced, c.variant, c.forced)
		}
	}
}
