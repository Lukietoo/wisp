// Package palette holds the color schemes wisp paints with.
package palette

// RGB is an 8-bit color.
type RGB struct{ R, G, B uint8 }

// Palette is a background plus the ink colors particles draw with.
type Palette struct {
	Name string
	BG   RGB
	Inks []RGB
}

func hex(v uint32) RGB { return RGB{uint8(v >> 16), uint8(v >> 8), uint8(v)} }

// All lists every built-in palette, in UI order.
var All = []Palette{
	{"aurora", hex(0x05060f), []RGB{hex(0x3cf2c3), hex(0x2a9df4), hex(0x9b5de5), hex(0xf15bb5), hex(0xc6fff1)}},
	{"ember", hex(0x0d0503), []RGB{hex(0xff5400), hex(0xff8500), hex(0xffb700), hex(0xd00000), hex(0xffe8c2)}},
	{"tide", hex(0x020b14), []RGB{hex(0x00b4d8), hex(0x48cae4), hex(0x90e0ef), hex(0x0077b6), hex(0xcaf0f8)}},
	{"moss", hex(0x070b06), []RGB{hex(0x8ac926), hex(0x52b788), hex(0xd8f3dc), hex(0x2d6a4f), hex(0xe9c46a)}},
	{"vapor", hex(0x0f0520), []RGB{hex(0xff71ce), hex(0x01cdfe), hex(0x05ffa1), hex(0xb967ff), hex(0xfffb96)}},
	{"paper", hex(0xf3eee3), []RGB{hex(0x1d3557), hex(0xe63946), hex(0x457b9d), hex(0x2a2a2a), hex(0xbc6c25)}},
	{"mono", hex(0x080808), []RGB{hex(0xffffff), hex(0xbdbdbd), hex(0x8a8a8a), hex(0xe0e0e0)}},
}

// ByName returns the palette with the given name, or the first palette.
func ByName(name string) Palette {
	for _, p := range All {
		if p.Name == name {
			return p
		}
	}
	return All[0]
}

// Light reports whether the background is light (so trails should darken).
func (p Palette) Light() bool {
	return int(p.BG.R)+int(p.BG.G)+int(p.BG.B) > 3*128
}
