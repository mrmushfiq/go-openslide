package openslide

/*
#cgo pkg-config: openslide
#include <openslide.h>
#include <stdlib.h>
*/
import "C"
import (
	"sync"
	"unsafe"
)

// Slide wraps an OpenSlide handle with lifecycle management.
// It is safe for concurrent use.
type Slide struct {
	osr    *C.openslide_t
	mu     sync.RWMutex
	closed bool
}

// Open opens a whole slide image file and returns a Slide.
// The caller must call Close() when done.
func Open(path string) (*Slide, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))

	osr := C.openslide_open(cpath)
	if osr == nil {
		return nil, ErrUnsupportedFormat
	}

	s := &Slide{osr: osr}

	if err := s.checkError(); err != nil {
		C.openslide_close(osr)
		return nil, err
	}

	return s, nil

}

// Close releases the OpenSlide handle.
// It is safe to call Close multiple times.
func (s *Slide) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	s.closed = true
	C.openslide_close(s.osr)
	return nil
}

// checkError checks the OpenSlide error state on the handle.
// Must be called with at least a read lock held, except during Open.
func (s *Slide) checkError() error {
	cmsg := C.openslide_get_error(s.osr)
	if cmsg != nil {
		return &ErrOpenSlide{msg: C.GoString(cmsg)}
	}
	return nil
}

// LevelCount returns the number of zoom levels in the slide.

func (s *Slide) LevelCount() (int32, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return 0, ErrSlideClosed
	}
	count := C.openslide_get_level_count(s.osr)

	if err := s.checkError(); err != nil {
		return 0, err
	}

	return int32(count), nil
}

// Level10Dimensions returns the width and hight ov the full resolution lavel
func (s *Slide) Level0Dimensions() (w, h int64, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return 0, 0, ErrSlideClosed
	}

	var cw, ch C.int64_t
	C.openslide_get_level0_dimensions(s.osr, &cw, &ch)

	if err := s.checkError(); err != nil {
		return 0, 0, err
	}

	return int64(cw), int64(ch), nil
}

func (s *Slide) LevelDimensions(level int32) (w, h int64, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return 0, 0, ErrSlideClosed
	}

	var cw, ch C.int64_t
	C.openslide_get_level_dimensions(s.osr, C.int32_t(level), &cw, &ch)
	if err := s.checkError(); err != nil {
		return 0, 0, err
	}

	return int64(cw), int64(ch), nil
}

// LevelDownsample returns the downsample factor for the given level.
// Level 0 always returns 1.0. Level 1 might return 4.0, meaning it is
// 4x smaller than level 0 in each dimension.
func (s *Slide) LevelDownsample(level int32) (float64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return 0, ErrSlideClosed
	}

	ds := C.openslide_get_level_downsample(s.osr, C.int32_t(level))
	if err := s.checkError(); err != nil {
		return 0, err
	}

	return float64(ds), nil
}

// BestLevelForDownsample returns the best level to use for the given
// downsample factor. For example, passing 4.0 returns the level whose
// downsample factor is closest to 4.0 without exceeding it.
func (s *Slide) BestLevelForDownsample(downsample float64) (int32, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return 0, ErrSlideClosed
	}

	level := C.openslide_get_best_level_for_downsample(s.osr, C.double(downsample))
	if err := s.checkError(); err != nil {
		return 0, err
	}

	return int32(level), nil
}

// Properties returns the slide's metadata as a key-value map.
// Common keys include openslide.mpp-x, openslide.objective-power,
// and openslide.vendor

func (s *Slide) Properties() (Properties, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrSlideClosed
	}

	// Get the null-terminated array of property name C strings.
	// The array itself is owned by the library — do not free it.
	names := C.openslide_get_property_names(s.osr)
	if err := s.checkError(); err != nil {
		return nil, err
	}

	props := make(Properties)

	// Iterate the null-terminated array of C strings.
	// unsafe.Slice gives us a Go slice view over the C array.
	// We stop when we hit a nil pointer (the null terminator).

	for _, cname := range unsafe.Slice(names, 1024) {
		if cname == nil {
			break
		}
		key := C.GoString(cname)
		cval := C.openslide_get_property_value(s.osr, cname)
		if cval != nil {
			props[key] = C.GoString(cval)
		}
	}

	return props, nil
}
