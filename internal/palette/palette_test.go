package palette

import "testing"

func TestByName(t *testing.T) {
	if got := ByName("tide").Name; got != "tide" {
		t.Fatalf("got %q", got)
	}
	if got := ByName("nope").Name; got != All[0].Name {
		t.Fatalf("fallback: got %q", got)
	}
}

func TestPalettesValid(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range All {
		if seen[p.Name] {
			t.Fatalf("duplicate palette %q", p.Name)
		}
		seen[p.Name] = true
		if len(p.Inks) == 0 {
			t.Fatalf("palette %q has no inks", p.Name)
		}
	}
	if !ByName("paper").Light() || ByName("aurora").Light() {
		t.Fatal("Light() misclassified a palette")
	}
}
