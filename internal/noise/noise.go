// Package noise implements seeded 3D gradient (Perlin) noise.
package noise

import "math/rand"

// Perlin is a seeded 3D gradient noise generator.
type Perlin struct {
	perm [512]uint8
}

// New returns a Perlin generator whose permutation table is derived from seed.
func New(seed int64) *Perlin {
	r := rand.New(rand.NewSource(seed))
	p := &Perlin{}
	base := r.Perm(256)
	for i := 0; i < 512; i++ {
		p.perm[i] = uint8(base[i&255])
	}
	return p
}

func fade(t float64) float64 { return t * t * t * (t*(t*6-15) + 10) }

func lerp(t, a, b float64) float64 { return a + t*(b-a) }

func grad(hash uint8, x, y, z float64) float64 {
	h := hash & 15
	u := x
	if h >= 8 {
		u = y
	}
	var v float64
	switch {
	case h < 4:
		v = y
	case h == 12 || h == 14:
		v = x
	default:
		v = z
	}
	if h&1 != 0 {
		u = -u
	}
	if h&2 != 0 {
		v = -v
	}
	return u + v
}

func floor(x float64) int {
	i := int(x)
	if x < float64(i) {
		i--
	}
	return i
}

// Noise3 returns noise in roughly [-1, 1] at (x, y, z).
func (p *Perlin) Noise3(x, y, z float64) float64 {
	xi, yi, zi := floor(x), floor(y), floor(z)
	x -= float64(xi)
	y -= float64(yi)
	z -= float64(zi)
	X, Y, Z := xi&255, yi&255, zi&255

	u, v, w := fade(x), fade(y), fade(z)
	pm := &p.perm

	a := int(pm[X]) + Y
	aa := int(pm[a]) + Z
	ab := int(pm[a+1]) + Z
	b := int(pm[X+1]) + Y
	ba := int(pm[b]) + Z
	bb := int(pm[b+1]) + Z

	return lerp(w,
		lerp(v,
			lerp(u, grad(pm[aa], x, y, z), grad(pm[ba], x-1, y, z)),
			lerp(u, grad(pm[ab], x, y-1, z), grad(pm[bb], x-1, y-1, z))),
		lerp(v,
			lerp(u, grad(pm[aa+1], x, y, z-1), grad(pm[ba+1], x-1, y, z-1)),
			lerp(u, grad(pm[ab+1], x, y-1, z-1), grad(pm[bb+1], x-1, y-1, z-1))))
}

// FBM sums octaves of noise (fractal Brownian motion), normalized to ~[-1, 1].
func (p *Perlin) FBM(x, y, z float64, octaves int) float64 {
	var sum, amp, norm float64 = 0, 1, 0
	for i := 0; i < octaves; i++ {
		sum += amp * p.Noise3(x, y, z)
		norm += amp
		amp *= 0.5
		x *= 2
		y *= 2
		z *= 2
	}
	if norm == 0 {
		return 0
	}
	return sum / norm
}
