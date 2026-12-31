package openslide

import (
	"image"
	"os"
	"testing"
)

// checkerSlide is built by scripts/make-checker-fixture.sh: a 2048x1536
// 1px black/white checkerboard with levels at downsample 1, 4 and 16.
const checkerSlide = "testdata/checker.tiff"

func openChecker(t *testing.T) *Slide {
	t.Helper()
	if _, err := os.Stat(checkerSlide); err != nil {
		t.Skip("run scripts/make-checker-fixture.sh to build " + checkerSlide)
	}
	s, err := Open(checkerSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func solid(w, h int, c [4]uint8) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:i+4], c[:])
	}
	return img
}

// A DZ level one step below full resolution is read from OpenSlide level 0 at
// 2x and downsampled. Area averaging turns the 1px checkerboard into grey;
// nearest-neighbour would pick one phase and give solid black or white.
func TestGetTileDownsampleAveragesCheckerboard(t *testing.T) {
	s := openChecker(t)
	dz, err := NewDeepZoomGenerator(s, 254, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	level := dz.LevelCount() - 2
	tile, err := dz.GetTile(level, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := tile.Bounds().Dx(); got != 256 {
		t.Fatalf("interior tile width = %d, want 256", got)
	}
	for i := 0; i < len(tile.Pix); i += 4 {
		for c := 0; c < 3; c++ {
			if v := tile.Pix[i+c]; v < 126 || v > 129 {
				t.Fatalf("pixel %d channel %d = %d, want ~128 (aliased)", i/4, c, v)
			}
		}
		if tile.Pix[i+3] != 255 {
			t.Fatalf("pixel %d alpha = %d, want 255", i/4, tile.Pix[i+3])
		}
	}
}

func TestResizeAreaPreservesMean(t *testing.T) {
	tests := []struct {
		name   string
		sw, sh int
		dw, dh int
	}{
		{"exact 2x", 8, 8, 4, 4},
		{"exact 4x", 16, 8, 4, 2},
		{"non-integer", 7, 5, 3, 2},
		{"one pixel smaller", 255, 255, 254, 254},
		{"upscale by one", 3, 3, 4, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := image.NewNRGBA(image.Rect(0, 0, tt.sw, tt.sh))
			for y := 0; y < tt.sh; y++ {
				for x := 0; x < tt.sw; x++ {
					o := y*src.Stride + x*4
					v := uint8(255 * ((x + y) & 1))
					src.Pix[o], src.Pix[o+1], src.Pix[o+2], src.Pix[o+3] = v, v, v, 255
				}
			}
			dst := resizeArea(src, tt.dw, tt.dh)
			if dst.Bounds().Dx() != tt.dw || dst.Bounds().Dy() != tt.dh {
				t.Fatalf("size = %v, want %dx%d", dst.Bounds(), tt.dw, tt.dh)
			}
			for i := 3; i < len(dst.Pix); i += 4 {
				if dst.Pix[i] != 255 {
					t.Fatalf("alpha = %d, want 255", dst.Pix[i])
				}
			}
			mean := func(img *image.NRGBA) float64 {
				var sum float64
				for i := 0; i < len(img.Pix); i += 4 {
					sum += float64(img.Pix[i])
				}
				return sum / float64(len(img.Pix)/4)
			}
			if d := mean(dst) - mean(src); d < -12 || d > 12 {
				t.Fatalf("mean changed by %.1f", d)
			}
		})
	}
}

// The smallest DZ levels can shrink a whole OpenSlide level to a few pixels.
// Weights must stay accurate over thousands of taps. The image is dark on the
// left half and bright on the right, so misplaced weight shifts the result.
func TestResizeAreaLargeFactors(t *testing.T) {
	for _, sz := range [][2]int{{1500, 20}, {3000, 20}, {6000, 20}, {9000, 20}, {4200, 4200}} {
		src := image.NewNRGBA(image.Rect(0, 0, sz[0], sz[1]))
		for i := 0; i < len(src.Pix); i += 4 {
			var v uint8
			if (i/4)%sz[0] >= sz[0]/2 {
				v = 200
			}
			src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] = v, v, v, 255
		}
		got := resizeArea(src, 1, 1).Pix
		if got[0] < 99 || got[0] > 101 || got[3] != 255 {
			t.Errorf("%dx%d: got %v, want ~100 with alpha 255", sz[0], sz[1], got)
		}
	}
}

func TestCompositeOnto(t *testing.T) {
	tests := []struct {
		name string
		in   [4]uint8
		bg   [3]uint8
		want [4]uint8
	}{
		{"transparent becomes white", [4]uint8{0, 0, 0, 0}, [3]uint8{255, 255, 255}, [4]uint8{255, 255, 255, 255}},
		{"transparent becomes slide background", [4]uint8{0, 0, 0, 0}, [3]uint8{0x10, 0x20, 0x30}, [4]uint8{0x10, 0x20, 0x30, 255}},
		{"opaque unchanged", [4]uint8{10, 20, 30, 255}, [3]uint8{255, 255, 255}, [4]uint8{10, 20, 30, 255}},
		{"half alpha blends", [4]uint8{0, 0, 0, 128}, [3]uint8{255, 255, 255}, [4]uint8{127, 127, 127, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := solid(3, 2, tt.in)
			compositeOnto(img, tt.bg)
			for i := 0; i < len(img.Pix); i += 4 {
				if got := [4]uint8(img.Pix[i : i+4]); got != tt.want {
					t.Fatalf("pixel = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestBackgroundColorProperty(t *testing.T) {
	tests := []struct {
		val  string
		want [3]uint8
	}{
		{"", [3]uint8{255, 255, 255}},
		{"102030", [3]uint8{0x10, 0x20, 0x30}},
		{"zzzzzz", [3]uint8{255, 255, 255}},
		{"fff", [3]uint8{255, 255, 255}},
	}
	for _, tt := range tests {
		p := Properties{}
		if tt.val != "" {
			p[PropertyBackgroundColor] = tt.val
		}
		if got := p.backgroundColor(); got != tt.want {
			t.Errorf("backgroundColor(%q) = %v, want %v", tt.val, got, tt.want)
		}
	}
}

// Reading outside the slide gives transparent pixels; GetTile must return
// them as the background color, not black (GetTile applies the same step).
func TestTransparentRegionCompositesToWhite(t *testing.T) {
	s := openChecker(t)
	dz, err := NewDeepZoomGenerator(s, 254, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	img, err := s.ReadRegion(-64, -64, 0, 64, 64)
	if err != nil {
		t.Fatal(err)
	}
	compositeOnto(img, dz.bg)
	for i := 0; i < len(img.Pix); i += 4 {
		if got := [4]uint8(img.Pix[i : i+4]); got != [4]uint8{255, 255, 255, 255} {
			t.Fatalf("pixel %d = %v, want white", i/4, got)
		}
	}
}

func BenchmarkGetTile(b *testing.B) {
	if _, err := os.Stat(checkerSlide); err != nil {
		b.Skip("run scripts/make-checker-fixture.sh")
	}
	s, err := Open(checkerSlide)
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	dz, err := NewDeepZoomGenerator(s, 254, 1, false)
	if err != nil {
		b.Fatal(err)
	}
	for _, bc := range []struct {
		name  string
		level int
	}{
		{"full-res", dz.LevelCount() - 1},
		{"2x-downsample", dz.LevelCount() - 2},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := dz.GetTile(bc.level, 1, 1); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
