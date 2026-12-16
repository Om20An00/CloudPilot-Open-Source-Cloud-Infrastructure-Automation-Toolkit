package password

import (
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		p, err := Generate(24)
		if err != nil {
			t.Fatal(err)
		}
		if len(p) != 24 {
			t.Fatalf("len = %d, want 24", len(p))
		}
		for _, set := range []string{lower, upper, digits, symbols} {
			if !strings.ContainsAny(p, set) {
				t.Fatalf("password %q missing a character class from %q", p, set)
			}
		}
		seen[p] = true
	}
	if len(seen) < 50 {
		t.Fatal("expected unique passwords")
	}
}

func TestGenerateMinimumLength(t *testing.T) {
	p, err := Generate(3)
	if err != nil || len(p) != 12 {
		t.Fatalf("got %q, %v; want 12 chars", p, err)
	}
}
