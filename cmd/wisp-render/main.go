// Command wisp-render paints a flow field headlessly and writes a PNG.
//
//	go run ./cmd/wisp-render -palette ember -seed 42 -mirror 2 -o ember.png
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"time"

	"github.com/Lukietoo/wisp/internal/field"
	"github.com/Lukietoo/wisp/internal/palette"
)

func main() {
	def := field.Default()
	var (
		w       = flag.Int("w", 1600, "image width")
		h       = flag.Int("h", 900, "image height")
		seed    = flag.Int64("seed", time.Now().UnixNano()%1_000_000, "noise seed")
		pal     = flag.String("palette", "aurora", "palette: "+names())
		frames  = flag.Int("frames", 420, "simulation steps to run")
		out     = flag.String("o", "wisp.png", "output file")
		parts   = flag.Int("particles", 7000, "particle count")
		scale   = flag.Float64("scale", def.Scale, "noise scale")
		curl    = flag.Float64("curl", def.Curl, "turns per noise unit")
		speed   = flag.Float64("speed", def.Speed, "particle speed")
		alpha   = flag.Float64("alpha", def.Alpha, "ink opacity 0..1")
		fade    = flag.Float64("fade", def.Fade, "trail fade 0..1")
		octaves = flag.Int("octaves", def.Octaves, "fBm octaves 1..6")
		mirror  = flag.Int("mirror", 1, "symmetry: 1, 2 or 4")
		drift   = flag.Float64("drift", def.Drift, "field evolution speed")
	)
	flag.Parse()

	cfg := field.Config{
		Particles: *parts, Scale: *scale, Curl: *curl, Speed: *speed,
		Alpha: *alpha, Fade: *fade, Octaves: *octaves, Mirror: *mirror, Drift: *drift,
	}
	sim := field.New(*w, *h, *seed, palette.ByName(*pal), cfg)

	start := time.Now()
	for i := 0; i < *frames; i++ {
		sim.Step()
	}

	img := &image.NRGBA{Pix: sim.Pixels(), Stride: sim.W * 4, Rect: image.Rect(0, 0, sim.W, sim.H)}
	f, err := os.Create(*out)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fail(err)
	}
	fmt.Printf("✦ %s  seed=%d palette=%s  %d frames in %s\n",
		*out, *seed, *pal, *frames, time.Since(start).Round(time.Millisecond))
}

func names() string {
	n := make([]string, len(palette.All))
	for i, p := range palette.All {
		n[i] = p.Name
	}
	return strings.Join(n, ", ")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "wisp-render:", err)
	os.Exit(1)
}
