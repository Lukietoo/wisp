// Package field simulates particles drifting through an evolving noise
// field and paints their trails into an RGBA pixel buffer.
//
// It has no browser dependencies, so it can be tested (and reused) anywhere.
package field

import (
	"math"
	"math/rand"

	"github.com/Lukietoo/wisp/internal/noise"
	"github.com/Lukietoo/wisp/internal/palette"
)

// Config tunes the simulation. All fields are safe to change between frames
// via (*Sim).SetConfig.
type Config struct {
	Particles int     // number of live particles
	Scale     float64 // noise frequency; smaller = broader, lazier curves
	Speed     float64 // pixels per step
	Curl      float64 // how many full turns the noise maps onto
	Fade      float64 // 0..1, how quickly trails dissolve back to background
	Alpha     float64 // 0..1, ink opacity per stroke
	Drift     float64 // how fast the field itself evolves over time
	Octaves   int     // fBm octaves, 1..6
	Mirror    int     // 1 (none), 2 (bilateral) or 4 (quad) symmetry
}

// Default is a pleasant starting point.
func Default() Config {
	return Config{
		Particles: 4000,
		Scale:     0.0022,
		Speed:     1.6,
		Curl:      2.0,
		Fade:      0.012,
		Alpha:     0.28,
		Drift:     0.0016,
		Octaves:   3,
		Mirror:    1,
	}
}

func (c Config) sanitized() Config {
	clampF := func(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
	c.Particles = max(1, min(60000, c.Particles))
	c.Octaves = max(1, min(6, c.Octaves))
	if c.Mirror != 2 && c.Mirror != 4 {
		c.Mirror = 1
	}
	// NaN slips through math.Min/Max, and ±Inf turns every angle into NaN, so
	// either would freeze the particles. Fall back to the default instead.
	d := Default()
	finite := func(v, def float64) float64 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return def
		}
		return v
	}
	c.Scale = clampF(finite(c.Scale, d.Scale), 1e-5, 0.1)
	c.Speed = clampF(finite(c.Speed, d.Speed), 0.05, 20)
	c.Fade = clampF(finite(c.Fade, d.Fade), 0, 1)
	c.Alpha = clampF(finite(c.Alpha, d.Alpha), 0, 1)
	c.Curl = finite(c.Curl, d.Curl)
	c.Drift = finite(c.Drift, d.Drift)
	return c
}

type particle struct {
	x, y   float64
	vx, vy float64
	age    int
	life   int
	ink    uint8
}

// Sim is a running flow-field simulation.
type Sim struct {
	W, H  int
	cfg   Config
	pal   palette.Palette
	noise *noise.Perlin
	rng   *rand.Rand
	pix   []byte
	parts []particle
	t     float64
	frame int

	ptrX, ptrY float64
	ptrOn      bool
}

// New creates a simulation of size w×h.
func New(w, h int, seed int64, pal palette.Palette, cfg Config) *Sim {
	s := &Sim{
		pal:   pal,
		noise: noise.New(seed),
		rng:   rand.New(rand.NewSource(seed ^ 0x5eed)),
	}
	s.cfg = cfg.sanitized()
	s.Resize(w, h)
	return s
}

// Resize changes the canvas size, clearing the image and respawning particles.
func (s *Sim) Resize(w, h int) {
	s.W, s.H = max(1, w), max(1, h)
	s.pix = make([]byte, s.W*s.H*4)
	s.Clear()
	s.parts = s.parts[:0]
	s.fillParticles()
}

// Reseed swaps the noise field (and particle randomness) for a new seed.
func (s *Sim) Reseed(seed int64) {
	s.noise = noise.New(seed)
	s.rng = rand.New(rand.NewSource(seed ^ 0x5eed))
	s.t = 0
	s.Clear()
	for i := range s.parts {
		s.spawn(&s.parts[i])
	}
}

// SetPalette changes colors and repaints the background.
func (s *Sim) SetPalette(p palette.Palette) {
	s.pal = p
	s.Clear()
	for i := range s.parts {
		s.parts[i].ink = uint8(s.rng.Intn(len(p.Inks)))
	}
}

// SetConfig applies new tuning, growing or shrinking the particle pool.
func (s *Sim) SetConfig(c Config) {
	s.cfg = c.sanitized()
	if len(s.parts) > s.cfg.Particles {
		s.parts = s.parts[:s.cfg.Particles]
	}
	s.fillParticles()
}

// Config returns the active configuration.
func (s *Sim) Config() Config { return s.cfg }

// Pixels exposes the RGBA buffer (row-major, 4 bytes per pixel).
func (s *Sim) Pixels() []byte { return s.pix }

// Clear paints the whole canvas with the background color.
func (s *Sim) Clear() {
	bg := s.pal.BG
	for i := 0; i < len(s.pix); i += 4 {
		s.pix[i], s.pix[i+1], s.pix[i+2], s.pix[i+3] = bg.R, bg.G, bg.B, 255
	}
}

// SetPointer makes particles near (x, y) swirl around it while active.
func (s *Sim) SetPointer(x, y float64, active bool) {
	s.ptrX, s.ptrY, s.ptrOn = x, y, active
}

// Burst respawns n particles at (x, y) flying outward.
func (s *Sim) Burst(x, y float64, n int) {
	for k := 0; k < n && len(s.parts) > 0; k++ {
		p := &s.parts[s.rng.Intn(len(s.parts))]
		a := s.rng.Float64() * 2 * math.Pi
		sp := s.cfg.Speed * (1 + 3*s.rng.Float64())
		p.x, p.y = x, y
		p.vx, p.vy = math.Cos(a)*sp, math.Sin(a)*sp
		p.age = 0
		p.life = 80 + s.rng.Intn(220)
	}
}

func (s *Sim) fillParticles() {
	for len(s.parts) < s.cfg.Particles {
		var p particle
		s.spawn(&p)
		p.age = s.rng.Intn(p.life) // stagger so they don't all die together
		s.parts = append(s.parts, p)
	}
}

func (s *Sim) spawn(p *particle) {
	p.x = s.rng.Float64() * float64(s.W)
	p.y = s.rng.Float64() * float64(s.H)
	p.vx, p.vy = 0, 0
	p.age = 0
	p.life = 120 + s.rng.Intn(400)
	p.ink = uint8(s.rng.Intn(len(s.pal.Inks)))
}

// Step advances the simulation one frame and paints it.
func (s *Sim) Step() {
	c := s.cfg
	s.frame++
	s.t += c.Drift
	s.fade(c.Fade)

	alpha := int(c.Alpha * 256)
	w, h := float64(s.W), float64(s.H)
	turn := 2 * math.Pi * c.Curl
	// Particles in mirrored modes only need to cover one sector.
	maxX, maxY := w, h
	if c.Mirror >= 2 {
		maxX = w / 2
	}
	if c.Mirror == 4 {
		maxY = h / 2
	}

	for i := range s.parts {
		p := &s.parts[i]
		if p.age >= p.life || p.x < 0 || p.y < 0 || p.x >= maxX || p.y >= maxY {
			s.spawn(p)
			p.x = s.rng.Float64() * maxX
			p.y = s.rng.Float64() * maxY
		}

		ang := s.noise.FBM(p.x*c.Scale, p.y*c.Scale, s.t, c.Octaves) * turn
		tx, ty := math.Cos(ang)*c.Speed, math.Sin(ang)*c.Speed

		if s.ptrOn {
			dx, dy := p.x-s.ptrX, p.y-s.ptrY
			d2 := dx*dx + dy*dy
			const r = 140.0
			if d2 < r*r && d2 > 1 {
				d := math.Sqrt(d2)
				f := (1 - d/r) * c.Speed * 2.5
				// tangential swirl plus a slight outward push
				tx += (-dy/d)*f + (dx/d)*f*0.3
				ty += (dx/d)*f + (dy/d)*f*0.3
			}
		}

		// ease velocity toward the field direction for smooth arcs
		p.vx += (tx - p.vx) * 0.25
		p.vy += (ty - p.vy) * 0.25
		ox, oy := p.x, p.y
		p.x += p.vx
		p.y += p.vy
		p.age++

		// taper opacity in and out over the particle's life
		life := float64(p.age) / float64(p.life)
		env := math.Sin(math.Min(1, life) * math.Pi)
		a := int(float64(alpha) * env)
		if a <= 0 {
			continue
		}
		ink := s.pal.Inks[int(p.ink)%len(s.pal.Inks)]
		s.strokeMirrored(ox, oy, p.x, p.y, ink, a)
	}
}

// Frame reports how many steps have run.
func (s *Sim) Frame() int { return s.frame }

func (s *Sim) strokeMirrored(x0, y0, x1, y1 float64, ink palette.RGB, a int) {
	s.line(x0, y0, x1, y1, ink, a)
	m := s.cfg.Mirror
	if m < 2 {
		return
	}
	w, h := float64(s.W-1), float64(s.H-1)
	s.line(w-x0, y0, w-x1, y1, ink, a)
	if m == 4 {
		s.line(x0, h-y0, x1, h-y1, ink, a)
		s.line(w-x0, h-y0, w-x1, h-y1, ink, a)
	}
}

// line draws an alpha-blended segment using a simple DDA.
func (s *Sim) line(x0, y0, x1, y1 float64, ink palette.RGB, a int) {
	dx, dy := x1-x0, y1-y0
	n := int(math.Ceil(math.Max(math.Abs(dx), math.Abs(dy))))
	if n < 1 {
		n = 1
	}
	if n > 64 { // ignore wild jumps (e.g. after a resize)
		return
	}
	sx, sy := dx/float64(n), dy/float64(n)
	x, y := x0, y0
	for k := 0; k <= n; k++ {
		s.blend(int(x), int(y), ink, a)
		x += sx
		y += sy
	}
}

func (s *Sim) blend(x, y int, c palette.RGB, a int) {
	if x < 0 || y < 0 || x >= s.W || y >= s.H {
		return
	}
	i := (y*s.W + x) * 4
	px := s.pix[i : i+3 : i+3]
	px[0] = uint8(int(px[0]) + (int(c.R)-int(px[0]))*a/256)
	px[1] = uint8(int(px[1]) + (int(c.G)-int(px[1]))*a/256)
	px[2] = uint8(int(px[2]) + (int(c.B)-int(px[2]))*a/256)
}

// fade pulls every pixel toward the background. It always moves at least one
// step so trails fully dissolve instead of leaving 8-bit rounding ghosts.
func (s *Sim) fade(f float64) {
	if f <= 0 {
		return
	}
	k := int(f * 256)
	// For gentle fades, work on alternate frames with a doubled rate to halve cost.
	if k < 24 {
		if s.frame%2 == 1 {
			return
		}
		k *= 2
	}
	bg := [3]int{int(s.pal.BG.R), int(s.pal.BG.G), int(s.pal.BG.B)}
	pix := s.pix
	for i := 0; i < len(pix); i += 4 {
		for c := 0; c < 3; c++ {
			v := int(pix[i+c])
			d := bg[c] - v
			if d == 0 {
				continue
			}
			step := d * k / 256
			if step == 0 {
				if d > 0 {
					step = 1
				} else {
					step = -1
				}
			}
			pix[i+c] = uint8(v + step)
		}
	}
}
