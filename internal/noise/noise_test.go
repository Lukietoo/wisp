package noise

import (
	"math"
	"testing"
)

func TestDeterministic(t *testing.T) {
	a, b := New(42), New(42)
	for i := 0; i < 100; i++ {
		x, y, z := float64(i)*0.37, float64(i)*1.13, float64(i)*0.05
		if a.Noise3(x, y, z) != b.Noise3(x, y, z) {
			t.Fatalf("same seed produced different values at %d", i)
		}
	}
}

func TestSeedsDiffer(t *testing.T) {
	a, b := New(1), New(2)
	same := 0
	for i := 0; i < 100; i++ {
		x := float64(i)*0.31 + 0.5
		if a.Noise3(x, x*0.7, 0.2) == b.Noise3(x, x*0.7, 0.2) {
			same++
		}
	}
	if same > 10 {
		t.Fatalf("different seeds agree too often: %d/100", same)
	}
}

func TestZeroAtLatticePoints(t *testing.T) {
	p := New(7)
	for i := -5; i <= 5; i++ {
		if v := p.Noise3(float64(i), float64(i*2), float64(-i)); v != 0 {
			t.Fatalf("expected 0 at integer lattice, got %v", v)
		}
	}
}

func TestRange(t *testing.T) {
	p := New(99)
	for i := 0; i < 20000; i++ {
		x := float64(i) * 0.0731
		v := p.FBM(x, x*0.37+3, x*0.11, 4)
		if math.IsNaN(v) || v < -1.05 || v > 1.05 {
			t.Fatalf("value out of range: %v", v)
		}
	}
}

func TestContinuity(t *testing.T) {
	p := New(3)
	const eps = 1e-4
	for i := 0; i < 1000; i++ {
		x := float64(i) * 0.013
		d := math.Abs(p.Noise3(x, 1.5, 2.5) - p.Noise3(x+eps, 1.5, 2.5))
		if d > 0.01 {
			t.Fatalf("discontinuity at x=%v: %v", x, d)
		}
	}
}

func BenchmarkNoise3(b *testing.B) {
	p := New(1)
	for i := 0; i < b.N; i++ {
		p.Noise3(float64(i)*0.01, 0.5, 0.25)
	}
}
