package panes

import (
	"regexp"
	"testing"
)

// JavaScript lets a later function take the place of an earlier one with the same name, and says nothing.
func TestNoFunctionOfThePageScriptTakesTheNameOfAnother(t *testing.T) {
	had := map[string]bool{}
	for _, found := range regexp.MustCompile(`(?m)^  (?:async )?function (\w+)`).FindAllStringSubmatch(pageScript, -1) {
		if had[found[1]] {
			t.Errorf("there are two functions called %s", found[1])
		}
		had[found[1]] = true
	}
	if len(had) < 50 {
		t.Errorf("only %d functions were found", len(had))
	}
}
