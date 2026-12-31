package openslide

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewDeepZoomGenerator(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	t.Logf("DZ level count: %d", dz.LevelCount())
}

func TestDeepZoomLevelDimensions(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	dims := dz.LevelDimensions()

	// DZ level 0 should be 1x1
	if dims[0][0] != 1 || dims[0][1] != 1 {
		t.Fatalf("expected DZ level 0 to be 1x1, got %dx%d", dims[0][0], dims[0][1])
	}

	// Last DZ level should match slide dimensions
	last := dims[len(dims)-1]
	slideW, slideH, err := s.Level0Dimensions()
	if err != nil {
		t.Fatalf("Level0Dimensions() failed: %v", err)
	}
	if last[0] != slideW || last[1] != slideH {
		t.Fatalf("expected last DZ level to be %dx%d, got %dx%d",
			slideW, slideH, last[0], last[1])
	}

	// Log all levels so we can see the pyramid
	for i, d := range dims {
		t.Logf("DZ level %d: %dx%d", i, d[0], d[1])
	}
}

func TestDeepZoomTileCount(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	count := dz.TileCount()
	if count <= 0 {
		t.Fatalf("expected positive tile count, got %d", count)
	}
	t.Logf("total tile count: %d", count)
}

func TestDeepZoomInvalidParams(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	// Zero tile size should fail
	_, err = NewDeepZoomGenerator(s, 0, 1, true)
	if err == nil {
		t.Fatal("expected error for tileSize=0, got nil")
	}

	// Negative overlap should fail
	_, err = NewDeepZoomGenerator(s, 254, -1, true)
	if err == nil {
		t.Fatal("expected error for overlap=-1, got nil")
	}
}

func TestGetDZI(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	dzi, err := dz.GetDZI("jpeg")
	if err != nil {
		t.Fatalf("GetDZI() failed: %v", err)
	}

	// Must contain the slide dimensions
	if !strings.Contains(dzi, "46000") {
		t.Fatalf("expected DZI to contain slide width 46000")
	}
	if !strings.Contains(dzi, "32914") {
		t.Fatalf("expected DZI to contain slide height 32914")
	}
	if !strings.Contains(dzi, "jpeg") {
		t.Fatalf("expected DZI to contain format jpeg")
	}

	t.Logf("DZI output:\n%s", dzi)
}

func TestGetDZIInvalidFormat(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	_, err = dz.GetDZI("bmp")
	if err == nil {
		t.Fatal("expected error for unsupported format, got nil")
	}
}

func TestGetTile(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	// Read the top-left tile at the highest DZ level (full resolution)
	lastLevel := dz.LevelCount() - 1
	tile, err := dz.GetTile(lastLevel, 0, 0)
	if err != nil {
		t.Fatalf("GetTile() failed: %v", err)
	}

	bounds := tile.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		t.Fatalf("expected positive tile dimensions, got %v", bounds)
	}
	t.Logf("tile (level=%d, col=0, row=0) dimensions: %dx%d",
		lastLevel, bounds.Dx(), bounds.Dy())
}

func TestGetTileLowLevel(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	// Read a tile from a low DZ level (small overview)
	tile, err := dz.GetTile(8, 0, 0)
	if err != nil {
		t.Fatalf("GetTile() at low level failed: %v", err)
	}
	t.Logf("tile (level=8, col=0, row=0) dimensions: %dx%d",
		tile.Bounds().Dx(), tile.Bounds().Dy())
}

func TestGetTileInvalidLevel(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	_, err = dz.GetTile(999, 0, 0)
	if err == nil {
		t.Fatal("expected error for invalid level, got nil")
	}
}

func TestEncodeTileJPEG(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	tile, err := dz.GetTile(dz.LevelCount()-1, 0, 0)
	if err != nil {
		t.Fatalf("GetTile() failed: %v", err)
	}

	data, err := dz.EncodeTile(tile, "jpeg")
	if err != nil {
		t.Fatalf("EncodeTile() failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected non-empty JPEG bytes")
	}
	t.Logf("JPEG tile size: %d bytes", len(data))
}

func TestEncodeTilePNG(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		t.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	tile, err := dz.GetTile(dz.LevelCount()-1, 0, 0)
	if err != nil {
		t.Fatalf("GetTile() failed: %v", err)
	}

	data, err := dz.EncodeTile(tile, "png")
	if err != nil {
		t.Fatalf("EncodeTile() failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected non-empty PNG bytes")
	}
	t.Logf("PNG tile size: %d bytes", len(data))
}

func boundsProps(x, y, w, h string) Properties {
	return Properties{
		PropertyBoundsX: x, PropertyBoundsY: y,
		PropertyBoundsWidth: w, PropertyBoundsHeight: h,
	}
}

// With limitBounds, tiles must come from inside the bounds rectangle, not
// from the same position relative to the slide's top-left corner.
func TestGetTileLimitBoundsOffset(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	const bx, by = 20000, 12000
	props := boundsProps("20000", "12000", "8192", "4096")
	bounded, err := newDeepZoomGenerator(s, props, 254, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	unbounded, err := newDeepZoomGenerator(s, props, 254, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if last := bounded.LevelDimensions()[bounded.LevelCount()-1]; last != [2]int64{8192, 4096} {
		t.Fatalf("full-res dimensions = %v, want bounds size", last)
	}

	// Each case maps 1:1 onto an OpenSlide level, so pixels match exactly.
	for _, tt := range []struct {
		name    string
		osLevel int32
		scale   int64
	}{
		{"full-res", 0, 1},
		{"half-res", 1, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fromTop := int(tt.osLevel) + 1
			// Tile (1,1) starts at 254 minus 1px of overlap.
			got, err := bounded.GetTile(bounded.LevelCount()-fromTop, 1, 1)
			if err != nil {
				t.Fatal(err)
			}
			want, err := s.ReadRegion(bx+253*tt.scale, by+253*tt.scale, tt.osLevel, 256, 256)
			if err != nil {
				t.Fatal(err)
			}
			compositeOnto(want, bounded.bg)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Error("tile does not match the slide region inside the bounds")
			}

			// Guards against a blank region making the check above meaningless.
			origin, err := unbounded.GetTile(unbounded.LevelCount()-fromTop, 1, 1)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(got.Pix, origin.Pix) {
				t.Error("bounded tile is identical to the tile at the slide origin")
			}
		})
	}
}

func TestLimitBoundsInvalidUsesFullSlide(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	w, h, err := s.Level0Dimensions()
	if err != nil {
		t.Fatal(err)
	}
	for _, props := range []Properties{
		{},
		boundsProps("100", "100", "0", "500"),
		boundsProps("100", "100", "-5", "500"),
	} {
		dz, err := newDeepZoomGenerator(s, props, 254, 1, true)
		if err != nil {
			t.Fatal(err)
		}
		if dz.slideW != w || dz.slideH != h || dz.offsetX != 0 || dz.offsetY != 0 {
			t.Errorf("props %v: got %dx%d at (%d,%d), want full slide at origin",
				props, dz.slideW, dz.slideH, dz.offsetX, dz.offsetY)
		}
	}
}
