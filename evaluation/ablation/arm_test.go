package main

import (
	"testing"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

func TestArmSetup(t *testing.T) {
	target := TargetPrompt("debugging")
	for _, c := range []struct {
		arm, variant, prompt string
	}{
		{"none", "", ""},
		{"full", "full", ""},
		{"forced", "full", evalutil.ForcedPrompt},
		{"forced-criteria-only", "criteria-only", evalutil.ForcedPrompt},
		{"target-full", "full", target},
		{"target-criteria-only", "criteria-only", target},
	} {
		variant, prompt := armSetup(c.arm, "debugging")
		if variant != c.variant || prompt != c.prompt {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", c.arm, variant, prompt, c.variant, c.prompt)
		}
	}
}
