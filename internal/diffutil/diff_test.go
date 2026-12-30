package diffutil

import (
	"strings"
	"testing"
)

func TestUnifiedDiff(t *testing.T) {
	d := Unified("a.txt", "one\ntwo\nthree\n", "one\nTWO\nthree\n")
	if !strings.Contains(d, "--- a/a.txt") || !strings.Contains(d, "-two") || !strings.Contains(d, "+TWO") {
		t.Fatalf("unexpected diff:\n%s", d)
	}
	if Unified("a.txt", "same", "same") != "" {
		t.Fatal("expected empty diff")
	}
}
