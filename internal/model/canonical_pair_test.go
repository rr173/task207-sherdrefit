package model

import "testing"

func TestCanonicalPairOrderingInvariant(t *testing.T) {
	cases := []struct{ a, b string }{
		{"h1", "h2"},
		{"h2", "h1"},
		{"h1", "h1"},
		{"zzz", "aaa"},
	}
	for _, c := range cases {
		x, y := CanonicalPair(c.a, c.b)
		if x > y {
			t.Fatalf("CanonicalPair(%q,%q) = (%q,%q), not ordered", c.a, c.b, x, y)
		}
	}
}

func TestCanonicalPairIsDirectionInvariant(t *testing.T) {
	x1, y1 := CanonicalPair("h1", "h2")
	x2, y2 := CanonicalPair("h2", "h1")
	if x1 != x2 || y1 != y2 {
		t.Fatalf("CanonicalPair is direction-dependent: (%q,%q) vs (%q,%q)", x1, y1, x2, y2)
	}
}
