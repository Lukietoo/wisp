//go:build js && wasm

// Command wisp is the WebAssembly entry point. It exposes a small `wisp`
// object on the JS global scope that the page drives each animation frame.
package main

import (
	"syscall/js"

	"github.com/Lukietoo/wisp/internal/field"
	"github.com/Lukietoo/wisp/internal/palette"
)

var sim *field.Sim

func num(v js.Value, key string, def float64) float64 {
	f := v.Get(key)
	if f.Type() != js.TypeNumber {
		return def
	}
	return f.Float()
}

func configFrom(v js.Value, base field.Config) field.Config {
	if v.Type() != js.TypeObject {
		return base
	}
	return field.Config{
		Particles: int(num(v, "particles", float64(base.Particles))),
		Scale:     num(v, "scale", base.Scale),
		Speed:     num(v, "speed", base.Speed),
		Curl:      num(v, "curl", base.Curl),
		Fade:      num(v, "fade", base.Fade),
		Alpha:     num(v, "alpha", base.Alpha),
		Drift:     num(v, "drift", base.Drift),
		Octaves:   int(num(v, "octaves", float64(base.Octaves))),
		Mirror:    int(num(v, "mirror", float64(base.Mirror))),
	}
}

func configJS(c field.Config) map[string]any {
	return map[string]any{
		"particles": c.Particles, "scale": c.Scale, "speed": c.Speed,
		"curl": c.Curl, "fade": c.Fade, "alpha": c.Alpha, "drift": c.Drift,
		"octaves": c.Octaves, "mirror": c.Mirror,
	}
}

func fn(f func(args []js.Value) any) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any { return f(args) })
}

func main() {
	api := map[string]any{
		// init(width, height, seed, paletteName, config?)
		"init": fn(func(a []js.Value) any {
			cfg := field.Default()
			if len(a) > 4 {
				cfg = configFrom(a[4], cfg)
			}
			sim = field.New(a[0].Int(), a[1].Int(), int64(a[2].Int()), palette.ByName(a[3].String()), cfg)
			return configJS(sim.Config())
		}),
		// step(dst Uint8ClampedArray): advance one frame and copy pixels into dst.
		"step": fn(func(a []js.Value) any {
			sim.Step()
			js.CopyBytesToJS(a[0], sim.Pixels())
			return nil
		}),
		// copyPixels(dst): copy the current image without advancing the field.
		"copyPixels": fn(func(a []js.Value) any {
			js.CopyBytesToJS(a[0], sim.Pixels())
			return nil
		}),
		"resize":  fn(func(a []js.Value) any { sim.Resize(a[0].Int(), a[1].Int()); return nil }),
		"reseed":  fn(func(a []js.Value) any { sim.Reseed(int64(a[0].Int())); return nil }),
		"clear":   fn(func(a []js.Value) any { sim.Clear(); return nil }),
		"pointer": fn(func(a []js.Value) any { sim.SetPointer(a[0].Float(), a[1].Float(), a[2].Bool()); return nil }),
		"burst":   fn(func(a []js.Value) any { sim.Burst(a[0].Float(), a[1].Float(), a[2].Int()); return nil }),
		"setPalette": fn(func(a []js.Value) any {
			sim.SetPalette(palette.ByName(a[0].String()))
			return nil
		}),
		"setConfig": fn(func(a []js.Value) any {
			sim.SetConfig(configFrom(a[0], sim.Config()))
			return configJS(sim.Config())
		}),
		"palettes": fn(func(a []js.Value) any {
			out := make([]any, len(palette.All))
			for i, p := range palette.All {
				inks := make([]any, len(p.Inks))
				for j, c := range p.Inks {
					inks[j] = rgbCSS(c)
				}
				out[i] = map[string]any{"name": p.Name, "bg": rgbCSS(p.BG), "inks": inks}
			}
			return out
		}),
	}
	js.Global().Set("wisp", js.ValueOf(api))
	if ready := js.Global().Get("onWispReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {} // keep the Go runtime alive
}

func rgbCSS(c palette.RGB) string {
	const h = "0123456789abcdef"
	b := []byte{'#', h[c.R>>4], h[c.R&15], h[c.G>>4], h[c.G&15], h[c.B>>4], h[c.B&15]}
	return string(b)
}
