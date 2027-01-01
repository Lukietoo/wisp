package field

import (
	"bytes"
	"math"
	"testing"

	"github.com/Lukietoo/wisp/internal/palette"
)

func TestDeterministicFrames(t *testing.T) {
	pal := palette.ByName("aurora")
	a := New(200, 120, 11, pal, Default())
	b := New(200, 120, 11, pal, Default())
	for i := 0; i < 30; i++ {
		a.Step()
		b.Step()
	}
	if !bytes.Equal(a.Pixels(), b.Pixels()) {
		t.Fatal("identical seeds produced different images")
	}
}

// painted counts pixels that differ from the palette background.
func painted(s *Sim, bg palette.RGB) int {
	px := s.Pixels()
	n := 0
	for i := 0; i < len(px); i += 4 {
		if px[i] != bg.R || px[i+1] != bg.G || px[i+2] != bg.B {
			n++
		}
	}
	return n
}

func TestPaintsSomething(t *testing.T) {
	pal := palette.ByName("ember")
	s := New(160, 100, 1, pal, Default())
	for i := 0; i < 40; i++ {
		s.Step()
	}
	if n := painted(s, pal.BG); n < 160*100/20 {
		t.Fatalf("only %d pixels painted", n)
	}
}

// NaN or ±Inf in any setting (from the CLI's flag parsing, or a JS caller) used to
// freeze every particle or zero its ink, silently giving a blank canvas.
func TestNonFiniteSettingsFallBackToDefaults(t *testing.T) {
	pal := palette.ByName("ember")
	set := map[string]func(c *Config, v float64){
		"Scale": func(c *Config, v float64) { c.Scale = v },
		"Speed": func(c *Config, v float64) { c.Speed = v },
		"Curl":  func(c *Config, v float64) { c.Curl = v },
		"Fade":  func(c *Config, v float64) { c.Fade = v },
		"Alpha": func(c *Config, v float64) { c.Alpha = v },
		"Drift": func(c *Config, v float64) { c.Drift = v },
	}
	for name, apply := range set {
		for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			cfg := Default()
			apply(&cfg, bad)
			s := New(160, 100, 1, pal, cfg)
			got := s.Config()
			for _, v := range []float64{got.Scale, got.Speed, got.Curl, got.Fade, got.Alpha, got.Drift} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Errorf("%s=%v: sanitized config still has %v: %+v", name, bad, v, got)
				}
			}
			for i := 0; i < 40; i++ {
				s.Step()
			}
			for _, p := range s.parts {
				if math.IsNaN(p.x) || math.IsNaN(p.y) {
					t.Fatalf("%s=%v: particle position became NaN", name, bad)
				}
			}
			if n := painted(s, pal.BG); n < 160*100/20 {
				t.Errorf("%s=%v: only %d pixels painted", name, bad, n)
			}
		}
	}
}

func TestFadeReturnsToBackground(t *testing.T) {
	pal := palette.ByName("paper")
	cfg := Default()
	s := New(64, 64, 5, pal, cfg)
	for i := 0; i < 20; i++ {
		s.Step()
	}
	cfg.Alpha = 0
	cfg.Fade = 0.5
	s.SetConfig(cfg)
	for i := 0; i < 400; i++ {
		s.Step()
	}
	bg := pal.BG
	px := s.Pixels()
	for i := 0; i < len(px); i += 4 {
		if px[i] != bg.R || px[i+1] != bg.G || px[i+2] != bg.B {
			t.Fatalf("pixel %d did not fade: %v", i/4, px[i:i+3])
		}
	}
}

func TestSetConfigResizesPool(t *testing.T) {
	s := New(50, 50, 2, palette.All[0], Default())
	cfg := s.Config()
	cfg.Particles = 10
	s.SetConfig(cfg)
	if len(s.parts) != 10 {
		t.Fatalf("want 10 particles, got %d", len(s.parts))
	}
	cfg.Particles = 500
	s.SetConfig(cfg)
	if len(s.parts) != 500 {
		t.Fatalf("want 500 particles, got %d", len(s.parts))
	}
}

func TestSanitize(t *testing.T) {
	c := Config{Particles: -4, Octaves: 99, Mirror: 3, Alpha: 7, Fade: -1}.sanitized()
	if c.Particles != 1 || c.Octaves != 6 || c.Mirror != 1 || c.Alpha != 1 || c.Fade != 0 {
		t.Fatalf("unexpected sanitize result: %+v", c)
	}
}

func TestMirrorAndPointerDoNotPanic(t *testing.T) {
	cfg := Default()
	cfg.Mirror = 4
	s := New(90, 70, 3, palette.ByName("vapor"), cfg)
	s.SetPointer(45, 35, true)
	s.Burst(10, 10, 200)
	for i := 0; i < 50; i++ {
		s.Step()
	}
	s.Resize(30, 20)
	s.Step()
}

func BenchmarkStep(b *testing.B) {
	s := New(1280, 800, 1, palette.All[0], Default())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Step()
	}
}
