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
