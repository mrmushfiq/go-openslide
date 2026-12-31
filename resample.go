package openslide

import (
	"encoding/binary"
	"image"
	"strconv"
)

// PropertyBackgroundColor is the slide background color as an RRGGBB hex string.
const PropertyBackgroundColor = "openslide.background-color"

// backgroundColor returns the slide background color, or white when the
// property is absent or malformed.
func (p Properties) backgroundColor() [3]uint8 {
	white := [3]uint8{255, 255, 255}
	s := p[PropertyBackgroundColor]
	if len(s) != 6 {
		return white
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return white
	}
	return [3]uint8{uint8(v >> 16), uint8(v >> 8), uint8(v)}
}

// compositeOnto flattens img onto a solid background color in place, so
// transparent regions become the background instead of black. Every pixel is
// opaque afterwards. Fully opaque pixels are left untouched.
func compositeOnto(img *image.NRGBA, bg [3]uint8) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+w*4]
		if rowOpaque(row) {
			continue
		}
		for i := 0; i < len(row); i += 4 {
			a := uint32(row[i+3])
			if a == 255 {
				continue
			}
			ia := 255 - a
			row[i+0] = uint8((uint32(row[i+0])*a + uint32(bg[0])*ia + 127) / 255)
			row[i+1] = uint8((uint32(row[i+1])*a + uint32(bg[1])*ia + 127) / 255)
			row[i+2] = uint8((uint32(row[i+2])*a + uint32(bg[2])*ia + 127) / 255)
			row[i+3] = 255
		}
	}
}

// rowOpaque reports whether every pixel in an NRGBA row has alpha 255,
// checking two pixels per 64-bit load.
func rowOpaque(row []byte) bool {
	const alphas = 0xFF000000FF000000
	i := 0
	for ; i+8 <= len(row); i += 8 {
		if binary.LittleEndian.Uint64(row[i:])&alphas != alphas {
			return false
		}
	}
	for ; i < len(row); i += 4 {
		if row[i+3] != 255 {
			return false
		}
	}
	return true
}

// resizeArea resizes an opaque NRGBA image to w×h by area averaging: each
// destination pixel is the coverage-weighted mean of the source pixels under
// it. This avoids the aliasing of nearest-neighbour when downsampling.
func resizeArea(src *image.NRGBA, w, h int) *image.NRGBA {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	// The factor is capped so the box sums cannot overflow uint32.
	if sw%w == 0 && sh%h == 0 && sw/w == sh/h && sw/w <= 256 {
		return boxDownsample(src, w, h, sw/w)
	}
	// Separable: horizontal pass into tmp (w×sh), then vertical into dst.
	xw := areaWeights(sw, w)
	yw := areaWeights(sh, h)

	tmp := make([]uint32, w*sh*4)
	for y := 0; y < sh; y++ {
		srow := src.Pix[y*src.Stride:]
		trow := tmp[y*w*4:]
		for x, ws := range xw {
			var r, g, b, a uint32
			for _, t := range ws {
				o := t.idx * 4
				r += uint32(srow[o+0]) * t.w
				g += uint32(srow[o+1]) * t.w
				b += uint32(srow[o+2]) * t.w
				a += uint32(srow[o+3]) * t.w
			}
			trow[x*4+0], trow[x*4+1], trow[x*4+2], trow[x*4+3] = r, g, b, a
		}
	}

	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	const round = 1 << (2*weightBits - 1)
	for y, ws := range yw {
		drow := dst.Pix[y*dst.Stride:]
		for x := 0; x < w; x++ {
			var r, g, b, a uint64
			for _, t := range ws {
				o := (t.idx*w + x) * 4
				r += uint64(tmp[o+0]) * uint64(t.w)
				g += uint64(tmp[o+1]) * uint64(t.w)
				b += uint64(tmp[o+2]) * uint64(t.w)
				a += uint64(tmp[o+3]) * uint64(t.w)
			}
			drow[x*4+0] = uint8((r + round) >> (2 * weightBits))
			drow[x*4+1] = uint8((g + round) >> (2 * weightBits))
			drow[x*4+2] = uint8((b + round) >> (2 * weightBits))
			drow[x*4+3] = uint8((a + round) >> (2 * weightBits))
		}
	}
	return dst
}

// boxDownsample averages each k×k block of src into one pixel. Fast path for
// the common case where OpenSlide level spacing gives an exact integer factor.
func boxDownsample(src *image.NRGBA, w, h, k int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if k == 2 {
		for y := 0; y < h; y++ {
			r0 := src.Pix[2*y*src.Stride : 2*y*src.Stride+w*8]
			r1 := src.Pix[(2*y+1)*src.Stride : (2*y+1)*src.Stride+w*8]
			d := dst.Pix[y*dst.Stride : y*dst.Stride+w*4]
			for x := 0; x < w; x++ {
				o, q := x*8, x*4
				a, b := r0[o:o+8:o+8], r1[o:o+8:o+8]
				dd := d[q : q+4 : q+4]
				dd[0] = uint8((uint32(a[0]) + uint32(a[4]) + uint32(b[0]) + uint32(b[4]) + 2) >> 2)
				dd[1] = uint8((uint32(a[1]) + uint32(a[5]) + uint32(b[1]) + uint32(b[5]) + 2) >> 2)
				dd[2] = uint8((uint32(a[2]) + uint32(a[6]) + uint32(b[2]) + uint32(b[6]) + 2) >> 2)
				dd[3] = uint8((uint32(a[3]) + uint32(a[7]) + uint32(b[3]) + uint32(b[7]) + 2) >> 2)
			}
		}
		return dst
	}
	n := uint32(k * k)
	half := n / 2
	sums := make([]uint32, w*4)
	for y := 0; y < h; y++ {
		clear(sums)
		for dy := 0; dy < k; dy++ {
			srow := src.Pix[(y*k+dy)*src.Stride:]
			for x := 0; x < w; x++ {
				s := sums[x*4 : x*4+4]
				o := x * k * 4
				for dx := 0; dx < k; dx++ {
					s[0] += uint32(srow[o+0])
					s[1] += uint32(srow[o+1])
					s[2] += uint32(srow[o+2])
					s[3] += uint32(srow[o+3])
					o += 4
				}
			}
		}
		drow := dst.Pix[y*dst.Stride:]
		for i, s := range sums {
			drow[i] = uint8((s + half) / n)
		}
	}
	return dst
}

// weightBits is the fixed-point precision of the resize weights. A full
// horizontal sum (255<<16) still fits in uint32.
const weightBits = 16

type tap struct {
	idx int
	w   uint32
}

// areaWeights returns, for each of dn destination pixels, the source pixels
// covering it and their fixed-point weights (summing to 1<<weightBits).
func areaWeights(sn, dn int) [][]tap {
	out := make([][]tap, dn)
	scale := float64(sn) / float64(dn)
	const one = 1 << weightBits
	// Each destination pixel covers at most ceil(scale)+1 source pixels.
	backing := make([]tap, 0, dn*(int(scale)+2))
	for d := 0; d < dn; d++ {
		lo, hi := float64(d)*scale, float64(d+1)*scale
		start := len(backing)
		// Round the running coverage rather than each weight, so rounding
		// error does not accumulate over many taps and the sum is exact.
		var prev uint32
		for s := int(lo); s < sn && float64(s) < hi; s++ {
			cum := uint32((min(hi, float64(s+1))-lo)/scale*one + 0.5)
			if cum > prev {
				backing = append(backing, tap{s, cum - prev})
				prev = cum
			}
		}
		taps := backing[start:len(backing):len(backing)]
		// Float error in hi can leave the last source pixel a hair short.
		if len(taps) > 0 {
			taps[len(taps)-1].w += one - prev
		}
		out[d] = taps
	}
	return out
}
