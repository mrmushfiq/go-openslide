package openslide

/*
#cgo pkg-config: openslide
#include <openslide.h>
#include <stdlib.h>
*/
import "C"

// Cache wraps an OpenSlide tile cache for shared use across multiple slides.
// A single cache can be attached to multiple slides, allowing them to share
// a fixed memory budget for tile caching.

type Cache struct {
	cache *C.openslide_cache_t
}

// NewCache creates a new tile cache with the given capacity in bytes.
// A reasonable default is 256MB: NewCache(256 * 1024 * 1024)
func NewCache(capacityBytes int) (*Cache, error) {
	c := C.openslide_cache_create(C.size_t(capacityBytes))
	if c == nil {
		return nil, &ErrOpenSlide{msg: "failed to create cache"}
	}

	return &Cache{cache: c}, nil
}

// Release frees the cache. Must be called when the cache is no longer needed.
// All slides using this cache must be closed before releasing it.
func (c *Cache) Release() {
	if c.cache != nil {
		C.openslide_cache_release(c.cache)
		c.cache = nil
	}
}
