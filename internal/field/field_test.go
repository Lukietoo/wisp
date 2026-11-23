package field

import (
	"bytes"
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

func TestPaintsSomething(t *testing.T) {
	pal := palette.ByName("ember")
	s := New(160, 100, 1, pal, Default())
	for i := 0; i < 40; i++ {
		s.Step()
	}
	bg := pal.BG
	px := s.Pixels()
	painted := 0
	for i := 0; i < len(px); i += 4 {
		if px[i] != bg.R || px[i+1] != bg.G || px[i+2] != bg.B {
			painted++
		}
	}
	if painted < len(px)/4/20 {
		t.Fatalf("only %d pixels painted", painted)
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
