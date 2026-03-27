package openslide

/*
#cgo pkg-config: openslide
#include <openslide.h>
#include <stdlib.h>
*/
import "C"
import (
	"image"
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

// ReadRegion reads a region of the slide and returns it as a NRGBA image.
// x, Y are coordinates in the level 0 referance frame.
// w, h are the dimensions of the region to read at the given level.

func (s *Slide) ReadRegion(x, y int64, level int32, w, h int64) (*image.NRGBA, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrSlideClosed
	}

	if w <= 0 || h <= 0 {
		return nil, &ErrOpenSlide{msg: "region dimensions must be positive"}
	}

	// Allocate a Go slice to hold the pixel data.
	// Openslide writes pre-multiplied ARGB pixels as unit32 values.
	// Each pixel is 4 bytes, so total buffer size is w*h unit32 values
	buf := make([]uint32, w*h)

	C.openslide_read_region(
		s.osr,
		(*C.uint32_t)(unsafe.Pointer(&buf[0])),
		C.int64_t(x),
		C.int64_t(y),
		C.int32_t(level),
		C.int64_t(w),
		C.int64_t(h),
	)

	if err := s.checkError(); err != nil {
		return nil, err
	}

	// Convert the pre-multiplied ARGB to straight NRGBA
	img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	premultipliedToNRGBA(buf, img, int(w), int(h))

	return img, nil
}

// premultipliedToNRGBA converts OpenSlides's pre-multiplied ARGB pixels
// to  Go's straight NRGBA format.
// OpenSldie gives: ARGB pre-multiplied, packed into uint32 (native byte order)
// image.NRGBA wants: RGBA straight alpha, 4 bytes per pixel

func premultipliedToNRGBA(src []uint32, dst *image.NRGBA, w, h int) {
	for i := 0; i < w*h; i++ {
		pixel := src[i]

		a := uint8(pixel >> 24)
		r := uint8(pixel >> 16)
		g := uint8(pixel >> 8)
		b := uint8(pixel)

		if a != 0 && a != 255 {
			// Undo pre-mulitpication for partially transparent pixels
			// Pre-multiplied means: r = r_straight * a / 255
			// Straight means: r_straight = r * 255 / a
			r = uint8(uint16(r) * 255 / uint16(a))
			g = uint8(uint16(g) * 255 / uint16(a))
			b = uint8(uint16(b) * 255 / uint16(a))
		}

		off := i * 4
		dst.Pix[off+0] = r
		dst.Pix[off+1] = g
		dst.Pix[off+2] = b
		dst.Pix[off+3] = a
	}
}

func (s *Slide) AssociatedImageNames() ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrSlideClosed
	}

	names := C.openslide_get_associated_image_names(s.osr)

	if err := s.checkError(); err != nil {
		return nil, err
	}

	var result []string

	for _, cname := range unsafe.Slice(names, 256) {
		if cname == nil {
			break
		}

		result = append(result, C.GoString(cname))
	}

	return result, nil
}

// AssociatedImageDimensions returns the width and height of a named
// associated image.
func (s *Slide) AssociatedImageDimensions(name string) (w, h int64, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return 0, 0, ErrSlideClosed
	}

	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))

	var cw, ch C.int64_t
	C.openslide_get_associated_image_dimensions(s.osr, cname, &cw, &ch)
	if err := s.checkError(); err != nil {
		return 0, 0, err
	}

	return int64(cw), int64(ch), nil
}

// ReadAssociatedImage reads a named associated image and returns it as
// an NRGBA image.
func (s *Slide) ReadAssociatedImage(name string) (*image.NRGBA, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrSlideClosed
	}

	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))

	var cw, ch C.int64_t
	C.openslide_get_associated_image_dimensions(s.osr, cname, &cw, &ch)
	if err := s.checkError(); err != nil {
		return nil, err
	}

	w, h := int64(cw), int64(ch)
	buf := make([]uint32, w*h)

	C.openslide_read_associated_image(
		s.osr,
		cname,
		(*C.uint32_t)(unsafe.Pointer(&buf[0])),
	)
	if err := s.checkError(); err != nil {
		return nil, err
	}

	img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	premultipliedToNRGBA(buf, img, int(w), int(h))

	return img, nil
}

// ICCProfile returns the ICC color profile for the slide as a byte slice,
// or nil if the slide has no ICC profile.
func (s *Slide) ICCProfile() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrSlideClosed
	}

	// Step 1: get the size of the ICC profile in bytes.
	size := C.openslide_get_icc_profile_size(s.osr)
	if err := s.checkError(); err != nil {
		return nil, err
	}

	// A size of 0 means no ICC profile is available.
	if size == 0 {
		return nil, nil
	}

	// Step 2: allocate a Go byte slice of that size.
	buf := make([]byte, int(size))

	// Step 3: fill the buffer with the ICC profile bytes.
	C.openslide_read_icc_profile(
		s.osr,
		unsafe.Pointer(&buf[0]),
	)
	if err := s.checkError(); err != nil {
		return nil, err
	}

	return buf, nil
}

// AssociatedImageICCProfile returns the ICC color profile for a named
// associated image, or nil if none is available.
func (s *Slide) AssociatedImageICCProfile(name string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrSlideClosed
	}

	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))

	// Step 1: get size.
	size := C.openslide_get_associated_image_icc_profile_size(s.osr, cname)
	if err := s.checkError(); err != nil {
		return nil, err
	}

	// A size of 0 means no ICC profile for this associated image.
	if size == 0 {
		return nil, nil
	}

	// Step 2: allocate.
	buf := make([]byte, int(size))

	// Step 3: fill.
	C.openslide_read_associated_image_icc_profile(
		s.osr,
		cname,
		unsafe.Pointer(&buf[0]),
	)
	if err := s.checkError(); err != nil {
		return nil, err
	}

	return buf, nil
}

// SetCache attaches a shared tile cache to this slide.
// The cache must not be released while the slide is still open.
func (s *Slide) SetCache(c *Cache) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrSlideClosed
	}

	C.openslide_set_cache(s.osr, c.cache)
	return s.checkError()
}
