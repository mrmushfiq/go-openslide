package openslide

import (
	"errors"
	"testing"
)

const testSlide = "testdata/CMU-1.tiff"

func TestOpen(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()
}

func TestOpenInvalidFile(t *testing.T) {
	_, err := Open("testdata/nonexistent.tiff")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("expected ErrUnsupportedFormat, got %v", err)
	}
}

func TestDoubleClose(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("first Close() failed: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("second Close() should be safe, got: %v", err)
	}
}

func TestLevelCount(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	count, err := s.LevelCount()

	if err != nil {
		if err != nil {
			t.Fatalf("LevelCount() failed: %v", err)
		}
	}

	if count < 1 {
		t.Fatalf("expected at least 1 level, got %d", count)
	}

	t.Logf("level count: %d", count)

}

func TestLevel0Dimensions(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	w, h, err := s.Level0Dimensions()

	if err != nil {
		t.Fatalf("Level0Dimensions() failed: %v", err)
	}

	if w <= 0 || h <= 0 {
		t.Fatalf("expected positive dimensions, got %d x %d", w, h)
	}
	t.Logf("level 0 dimensions: %d x %d", w, h)
}

func TestLevelDimensions(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	w, h, err := s.LevelDimensions(0)
	if err != nil {
		t.Fatalf("LevelDimensions(0) failed: %v", err)
	}
	if w <= 0 || h <= 0 {
		t.Fatalf("expected positive dimensions, got %dx%d", w, h)
	}
	t.Logf("level 0 dimensions via LevelDimensions: %dx%d", w, h)
}

func TestLevelDimensionsClosedSlide(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	s.Close()

	_, _, err = s.LevelDimensions(0)
	if !errors.Is(err, ErrSlideClosed) {
		t.Fatalf("expected ErrSlideClosed, got %v", err)
	}
}

func TestLevelDownsample(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	// Level 0 always has downsample factor 1.0
	ds, err := s.LevelDownsample(0)
	if err != nil {
		t.Fatalf("LevelDownsample(0) failed: %v", err)
	}
	if ds != 1.0 {
		t.Fatalf("expected level 0 downsample = 1.0, got %f", ds)
	}

	// Higher levels should have downsample > 1.0
	count, _ := s.LevelCount()
	if count > 1 {
		ds1, err := s.LevelDownsample(1)
		if err != nil {
			t.Fatalf("LevelDownsample(1) failed: %v", err)
		}
		if ds1 <= 1.0 {
			t.Fatalf("expected level 1 downsample > 1.0, got %f", ds1)
		}
		t.Logf("level 1 downsample: %f", ds1)
	}
}

func TestBestLevelForDownsample(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	// Downsample 1.0 should always return level 0
	level, err := s.BestLevelForDownsample(1.0)
	if err != nil {
		t.Fatalf("BestLevelForDownsample(1.0) failed: %v", err)
	}
	if level != 0 {
		t.Fatalf("expected level 0 for downsample 1.0, got %d", level)
	}

	// Large downsample should return a high level
	level, err = s.BestLevelForDownsample(100.0)
	if err != nil {
		t.Fatalf("BestLevelForDownsample(100.0) failed: %v", err)
	}
	t.Logf("best level for downsample 100.0: %d", level)
}

func TestProperties(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	props, err := s.Properties()
	if err != nil {
		t.Fatalf("Properties() failed: %v", err)
	}
	if len(props) == 0 {
		t.Fatal("expected at least one property, got none")
	}

	// Log all properties so we can see what CMU-1.tiff contains
	for k, v := range props {
		t.Logf("%s = %s", k, v)
	}
}

func TestPropertiesClosedSlide(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	s.Close()

	_, err = s.Properties()
	if !errors.Is(err, ErrSlideClosed) {
		t.Fatalf("expected ErrSlideClosed, got %v", err)
	}
}

func TestReadRegion(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	// Read a 256x256 region from level 0
	img, err := s.ReadRegion(0, 0, 0, 256, 256)
	if err != nil {
		t.Fatalf("ReadRegion() failed: %v", err)
	}

	bounds := img.Bounds()
	if bounds.Dx() != 256 || bounds.Dy() != 256 {
		t.Fatalf("expected 256x256 image, got %dx%d", bounds.Dx(), bounds.Dy())
	}
	t.Logf("read region bounds: %v", bounds)
}

func TestReadRegionHigherLevel(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	// Read from level 4 — a much lower resolution
	img, err := s.ReadRegion(0, 0, 4, 512, 512)
	if err != nil {
		t.Fatalf("ReadRegion() at level 4 failed: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 512 || bounds.Dy() != 512 {
		t.Fatalf("expected 512x512 image, got %dx%d", bounds.Dx(), bounds.Dy())
	}
	t.Logf("level 4 region bounds: %v", bounds)
}

func TestReadRegionInvalidDimensions(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	_, err = s.ReadRegion(0, 0, 0, 0, 256)
	if err == nil {
		t.Fatal("expected error for zero width, got nil")
	}
}

func TestReadRegionClosedSlide(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	s.Close()

	_, err = s.ReadRegion(0, 0, 0, 256, 256)
	if !errors.Is(err, ErrSlideClosed) {
		t.Fatalf("expected ErrSlideClosed, got %v", err)
	}
}

func TestAssociatedImageNames(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	names, err := s.AssociatedImageNames()
	if err != nil {
		t.Fatalf("AssociatedImageNames() failed: %v", err)
	}

	t.Logf("associated images: %v", names)
}

func TestReadAssociatedImage(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	names, err := s.AssociatedImageNames()
	if err != nil {
		t.Fatalf("AssociatedImageNames() failed: %v", err)
	}

	if len(names) == 0 {
		t.Skip("no associated images in test slide")
	}

	img, err := s.ReadAssociatedImage(names[0])
	if err != nil {
		t.Fatalf("ReadAssociatedImage(%q) failed: %v", names[0], err)
	}

	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		t.Fatalf("expected positive dimensions, got %v", bounds)
	}
	t.Logf("associated image %q dimensions: %dx%d", names[0], bounds.Dx(), bounds.Dy())
}

func TestAssociatedImageNamesClosedSlide(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	s.Close()

	_, err = s.AssociatedImageNames()
	if !errors.Is(err, ErrSlideClosed) {
		t.Fatalf("expected ErrSlideClosed, got %v", err)
	}
}

func TestICCProfile(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	icc, err := s.ICCProfile()
	if err != nil {
		t.Fatalf("ICCProfile() failed: %v", err)
	}

	if icc == nil {
		t.Log("slide has no ICC profile (expected for generic TIFF)")
	} else {
		t.Logf("ICC profile size: %d bytes", len(icc))
	}
}

func TestICCProfileClosedSlide(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	s.Close()

	_, err = s.ICCProfile()
	if !errors.Is(err, ErrSlideClosed) {
		t.Fatalf("expected ErrSlideClosed, got %v", err)
	}
}

func TestVersion(t *testing.T) {
	v := Version()
	if v == "" {
		t.Fatal("expected non-empty version string")
	}
	t.Logf("OpenSlide version: %s", v)
}

func TestDetectVendor(t *testing.T) {
	vendor, err := DetectVendor(testSlide)
	if err != nil {
		t.Fatalf("DetectVendor() failed: %v", err)
	}
	if vendor == "" {
		t.Fatal("expected non-empty vendor for valid slide")
	}
	t.Logf("vendor: %s", vendor)
}

func TestDetectVendorUnknown(t *testing.T) {
	vendor, err := DetectVendor("testdata/nonexistent.tiff")
	if err != nil {
		t.Fatalf("DetectVendor() unexpected error: %v", err)
	}
	if vendor != "" {
		t.Fatalf("expected empty vendor for unknown file, got %q", vendor)
	}
}
