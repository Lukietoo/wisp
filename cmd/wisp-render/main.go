// Command wisp-render paints a flow field headlessly and writes a PNG.
//
//	go run ./cmd/wisp-render -palette ember -seed 42 -mirror 2 -o ember.png
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Lukietoo/wisp/internal/field"
	"github.com/Lukietoo/wisp/internal/palette"
)

// maxSide bounds each image dimension. 16384² RGBA is already 1 GiB, and
// anything much bigger dies with a Go runtime out-of-memory crash.
const maxSide = 16384

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "wisp-render:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	def := field.Default()
	fs := flag.NewFlagSet("wisp-render", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		w       = fs.Int("w", 1600, "image width")
		h       = fs.Int("h", 900, "image height")
		seed    = fs.Int64("seed", time.Now().UnixNano()%1_000_000, "noise seed")
		pal     = fs.String("palette", "aurora", "palette: "+names())
		frames  = fs.Int("frames", 420, "simulation steps to run")
		out     = fs.String("o", "wisp.png", "output file")
		parts   = fs.Int("particles", 7000, "particle count")
		scale   = fs.Float64("scale", def.Scale, "noise scale")
		curl    = fs.Float64("curl", def.Curl, "turns per noise unit")
		speed   = fs.Float64("speed", def.Speed, "particle speed")
		alpha   = fs.Float64("alpha", def.Alpha, "ink opacity 0..1")
		fade    = fs.Float64("fade", def.Fade, "trail fade 0..1")
		octaves = fs.Int("octaves", def.Octaves, "fBm octaves 1..6")
		mirror  = fs.Int("mirror", 1, "symmetry: 1, 2 or 4")
		drift   = fs.Float64("drift", def.Drift, "field evolution speed")
	)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q (flags go before it?)", fs.Arg(0))
	}

	// Mistakes here used to be ignored: an unknown palette drew aurora while the
	// summary line claimed otherwise, and a huge size crashed the Go runtime.
	p, ok := lookup(*pal)
	if !ok {
		return fmt.Errorf("unknown palette %q (choose from %s)", *pal, names())
	}
	if *w < 1 || *h < 1 || *w > maxSide || *h > maxSide {
		return fmt.Errorf("image size %d×%d is out of range: each side must be 1 to %d", *w, *h, maxSide)
	}
	if *frames < 0 {
		return fmt.Errorf("-frames must not be negative, got %d", *frames)
	}
	if *mirror != 1 && *mirror != 2 && *mirror != 4 {
		return fmt.Errorf("-mirror must be 1, 2 or 4, got %d", *mirror)
	}

	cfg := field.Config{
		Particles: *parts, Scale: *scale, Curl: *curl, Speed: *speed,
		Alpha: *alpha, Fade: *fade, Octaves: *octaves, Mirror: *mirror, Drift: *drift,
	}
	sim := field.New(*w, *h, *seed, p, cfg)

	start := time.Now()
	for i := 0; i < *frames; i++ {
		sim.Step()
	}

	img := &image.NRGBA{Pix: sim.Pixels(), Stride: sim.W * 4, Rect: image.Rect(0, 0, sim.W, sim.H)}
	if err := writePNG(*out, img); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "✦ %s  seed=%d palette=%s  %d frames in %s\n",
		*out, *seed, p.Name, *frames, time.Since(start).Round(time.Millisecond))
	return nil
}

// writePNG reports a failed Close too, since that is where a full disk shows up.
func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func lookup(name string) (palette.Palette, bool) {
	for _, p := range palette.All {
		if p.Name == name {
			return p, true
		}
	}
	return palette.Palette{}, false
}

func names() string {
	n := make([]string, len(palette.All))
	for i, p := range palette.All {
		n[i] = p.Name
	}
	return strings.Join(n, ", ")
}
