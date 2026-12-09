package gifrec

import (
	"bufio"
	"compress/lzw"
	"encoding/binary"
	"image"
	"image/color"
	"io"
)

// gifWriter writes an animated GIF one frame at a time. The standard
// image/gif package can only encode a complete list of frames, which for
// large boards would not fit in memory.
type gifWriter struct {
	w   *bufio.Writer
	err error
}

// newGIFWriter writes the header, the global palette (which must have 256
// entries) and an infinite-loop extension.
func newGIFWriter(w io.Writer, width, height int, pal color.Palette) *gifWriter {
	g := &gifWriter{w: bufio.NewWriterSize(w, 64*1024)}
	g.bytes([]byte("GIF89a"))
	g.u16(width, height)
	g.bytes([]byte{0xf7, idxBackground, 0}) // global table of 2^(7+1) entries
	for _, c := range pal {
		r, gr, b, _ := c.RGBA()
		g.bytes([]byte{uint8(r >> 8), uint8(gr >> 8), uint8(b >> 8)})
	}
	g.bytes([]byte{0x21, 0xff, 11})
	g.bytes([]byte("NETSCAPE2.0"))
	g.bytes([]byte{3, 1, 0, 0, 0}) // loop forever
	return g
}

// frame writes img at its own position on the canvas. Pixels with index
// idxTransparent leave what the previous frames drew; delay is in 1/100 s.
func (g *gifWriter) frame(img *image.Paletted, delay int) {
	// graphic control: disposal "do not dispose", transparency on
	g.bytes([]byte{0x21, 0xf9, 4, 1<<2 | 1})
	g.u16(delay)
	g.bytes([]byte{idxTransparent, 0})

	r := img.Rect
	g.bytes([]byte{0x2c})
	g.u16(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
	g.bytes([]byte{0, 8}) // no local palette; LZW minimum code size

	bw := &blockWriter{w: g}
	lz := lzw.NewWriter(bw, lzw.LSB, 8)
	for y := range r.Dy() {
		if _, err := lz.Write(img.Pix[y*img.Stride:][:r.Dx()]); err != nil && g.err == nil {
			g.err = err
		}
	}
	if err := lz.Close(); err != nil && g.err == nil {
		g.err = err
	}
	bw.flush()
	g.bytes([]byte{0})
}

// close writes the trailer and flushes.
func (g *gifWriter) close() error {
	g.bytes([]byte{0x3b})
	if err := g.w.Flush(); err != nil && g.err == nil {
		g.err = err
	}
	return g.err
}

func (g *gifWriter) bytes(b []byte) {
	if g.err == nil {
		_, g.err = g.w.Write(b)
	}
}

func (g *gifWriter) u16(vs ...int) {
	for _, v := range vs {
		g.bytes(binary.LittleEndian.AppendUint16(nil, uint16(v)))
	}
}

// blockWriter splits image data into the length-prefixed sub-blocks of at
// most 255 bytes that GIF requires.
type blockWriter struct {
	w   *gifWriter
	buf [256]byte
	n   int
}

func (b *blockWriter) Write(p []byte) (int, error) {
	for _, c := range p {
		b.buf[1+b.n] = c
		if b.n++; b.n == 255 {
			b.flush()
		}
	}
	return len(p), b.w.err
}

func (b *blockWriter) flush() {
	if b.n == 0 {
		return
	}
	b.buf[0] = byte(b.n)
	b.w.bytes(b.buf[:1+b.n])
	b.n = 0
}
