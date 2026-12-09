package gifrec

import (
	"image/color"
	"sync"
)

// Palette layout: one transparent entry for unchanged pixels in delta frames,
// the default background and foreground, the 16 ANSI colours, then the xterm
// 6×6×6 colour cube and a grey ramp for everything else.
const (
	idxTransparent = 0
	idxBackground  = 1
	idxForeground  = 2
	idxANSI        = 3 // ANSI colour n (0–15) is idxANSI+n
	idxCube        = idxANSI + 16
	idxGrey        = idxCube + 216
)

var ansiColours = [16]uint32{
	0x000000, 0xcd3131, 0x0dbc79, 0xe5e510, 0x2472c8, 0xbc3fbc, 0x11a8cd, 0xe5e5e5,
	0x666666, 0xf14c4c, 0x23d18b, 0xf5f543, 0x3b8eea, 0xd670d6, 0x29b8db, 0xffffff,
}

var cubeLevels = [6]uint8{0, 95, 135, 175, 215, 255}

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

// palette is the global colour table of every GIF.
var palette = func() color.Palette {
	p := make(color.Palette, 0, 256)
	p = append(p, color.RGBA{}, rgb(0x1e1e1e), rgb(0xcccccc))
	for _, c := range ansiColours {
		p = append(p, rgb(c))
	}
	for _, r := range cubeLevels {
		for _, g := range cubeLevels {
			for _, b := range cubeLevels {
				p = append(p, color.RGBA{r, g, b, 0xff})
			}
		}
	}
	for i := 0; len(p) < 256; i++ {
		v := uint8(8 + (23*i+1)/2) // 8 + 11.5·i, rounded
		p = append(p, color.RGBA{v, v, v, 0xff})
	}
	return p
}()

var (
	nearestMu    sync.Mutex
	nearestCache = map[[3]uint8]uint8{}
)

// nearest returns the opaque palette entry closest to the given colour.
func nearest(r, g, b uint8) uint8 {
	key := [3]uint8{r, g, b}
	nearestMu.Lock()
	defer nearestMu.Unlock()
	if i, ok := nearestCache[key]; ok {
		return i
	}
	best, bestD := uint8(idxBackground), -1
	for i := idxBackground; i < len(palette); i++ {
		c := palette[i].(color.RGBA)
		dr, dg, db := int(c.R)-int(r), int(c.G)-int(g), int(c.B)-int(b)
		if d := dr*dr + dg*dg + db*db; bestD < 0 || d < bestD {
			best, bestD = uint8(i), d
		}
	}
	nearestCache[key] = best
	return best
}

// colour256 maps an xterm 256-colour index to a palette entry.
func colour256(n int) uint8 {
	switch {
	case n < 16:
		return uint8(idxANSI + n)
	case n < 232:
		n -= 16
		return nearest(cubeLevels[n/36], cubeLevels[n/6%6], cubeLevels[n%6])
	default:
		v := uint8(8 + 10*(n-232))
		return nearest(v, v, v)
	}
}
