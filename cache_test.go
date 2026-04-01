package openslide

import (
	"testing"
)

func TestNewCache(t *testing.T) {
	cache, err := NewCache(256 * 1024 * 1024) // 256MB
	if err != nil {
		t.Fatalf("NewCache() failed: %v", err)
	}
	defer cache.Release()
}

func TestSetCache(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	cache, err := NewCache(128 * 1024 * 1024) // 128MB
	if err != nil {
		t.Fatalf("NewCache() failed: %v", err)
	}
	defer cache.Release()

	if err := s.SetCache(cache); err != nil {
		t.Fatalf("SetCache() failed: %v", err)
	}

	// Read a region to exercise the cache
	_, err = s.ReadRegion(0, 0, 0, 256, 256)
	if err != nil {
		t.Fatalf("ReadRegion() with cache failed: %v", err)
	}
}

func BenchmarkReadRegionNoCache(b *testing.B) {
	s, err := Open(testSlide)
	if err != nil {
		b.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := s.ReadRegion(0, 0, 0, 256, 256)
		if err != nil {
			b.Fatalf("ReadRegion() failed: %v", err)
		}
	}
}

func BenchmarkReadRegionWithCache(b *testing.B) {
	s, err := Open(testSlide)
	if err != nil {
		b.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	cache, err := NewCache(256 * 1024 * 1024)
	if err != nil {
		b.Fatalf("NewCache() failed: %v", err)
	}
	defer cache.Release()

	if err := s.SetCache(cache); err != nil {
		b.Fatalf("SetCache() failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Same region every iteration — should be a cache hit after first read
		_, err := s.ReadRegion(0, 0, 0, 256, 256)
		if err != nil {
			b.Fatalf("ReadRegion() failed: %v", err)
		}
	}
}

func BenchmarkDeepZoomTile(b *testing.B) {
	s, err := Open(testSlide)
	if err != nil {
		b.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		b.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	lastLevel := dz.LevelCount() - 1

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := dz.GetTile(lastLevel, 0, 0)
		if err != nil {
			b.Fatalf("GetTile() failed: %v", err)
		}
	}
}

func BenchmarkEncodeTileJPEG(b *testing.B) {
	s, err := Open(testSlide)
	if err != nil {
		b.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	dz, err := NewDeepZoomGenerator(s, 254, 1, true)
	if err != nil {
		b.Fatalf("NewDeepZoomGenerator() failed: %v", err)
	}

	// Get a tile once outside the loop — we're benchmarking encoding only
	tile, err := dz.GetTile(dz.LevelCount()-1, 0, 0)
	if err != nil {
		b.Fatalf("GetTile() failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := dz.EncodeTile(tile, "jpeg")
		if err != nil {
			b.Fatalf("EncodeTile() failed: %v", err)
		}
	}
}
