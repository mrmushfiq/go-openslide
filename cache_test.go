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

// Run benchmark test
// go test -bench=. -benchmem -benchtime=30s -count=3 ./...
func BenchmarkReadRegionNoCache(b *testing.B) {
	s, _ := Open(testSlide)
	defer s.Close()
	// no cache attached
	for i := 0; i < b.N; i++ {
		s.ReadRegion(0, 0, 0, 256, 256)
	}
}

func BenchmarkReadRegionWithCache(b *testing.B) {
	s, _ := Open(testSlide)
	defer s.Close()
	cache, _ := NewCache(256 * 1024 * 1024)
	defer cache.Release()
	s.SetCache(cache)
	for i := 0; i < b.N; i++ {
		// same region every time → cache hit after first read
		s.ReadRegion(0, 0, 0, 256, 256)
	}
}
