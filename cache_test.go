package openslide

import (
	"image"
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

// Note: cache benefits are minimal with local files due to OS filesystem
// caching. In production with remote storage (S3, NFS), cache hit rates
// dramatically reduce latency by avoiding network round trips.

func BenchmarkReadRegionNoCache(b *testing.B) {
	s, err := Open(testSlide)
	if err != nil {
		b.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	// Precompute a set of different regions across the slide
	// to simulate realistic tile server access patterns
	regions := [][2]int64{
		{0, 0},
		{256, 0},
		{512, 0},
		{0, 256},
		{256, 256},
		{512, 256},
		{0, 512},
		{256, 512},
		{512, 512},
		{1024, 1024},
		{2048, 2048},
		{4096, 4096},
		{8192, 8192},
		{16000, 16000},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := regions[i%len(regions)]
		_, err := s.ReadRegion(r[0], r[1], 0, 256, 256)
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

	regions := [][2]int64{
		{0, 0},
		{256, 0},
		{512, 0},
		{0, 256},
		{256, 256},
		{512, 256},
		{0, 512},
		{256, 512},
		{512, 512},
		{1024, 1024},
		{2048, 2048},
		{4096, 4096},
		{8192, 8192},
		{16000, 16000},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := regions[i%len(regions)]
		_, err := s.ReadRegion(r[0], r[1], 0, 256, 256)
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

	// Different tiles across the slide at full resolution
	tiles := [][2]int{
		{0, 0}, {1, 0}, {2, 0}, {3, 0},
		{0, 1}, {1, 1}, {2, 1}, {3, 1},
		{0, 2}, {1, 2}, {2, 2}, {3, 2},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		t := tiles[i%len(tiles)]
		_, err := dz.GetTile(lastLevel, t[0], t[1])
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

	// Get a few different tiles to encode
	tiles := make([]*image.NRGBA, 4)
	lastLevel := dz.LevelCount() - 1
	for i := 0; i < 4; i++ {
		tile, err := dz.GetTile(lastLevel, i, 0)
		if err != nil {
			b.Fatalf("GetTile() failed: %v", err)
		}
		tiles[i] = tile
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := dz.EncodeTile(tiles[i%4], "jpeg")
		if err != nil {
			b.Fatalf("EncodeTile() failed: %v", err)
		}
	}
}
