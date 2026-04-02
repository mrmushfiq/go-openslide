package openslide

import "errors"

// ErrSlideClosed is returned when an operation is attempted on a closed Slide.
var ErrSlideClosed = errors.New("openslide: slide is closed")

// ErrUnsupportedFormat is returned when OpenSlide cannot recognise the file
// format. This is returned by Open and DetectVendor.
var ErrUnsupportedFormat = errors.New("openslide: unsupported format")

// ErrOpenSlide wraps an error string returned by the OpenSlide C library
// via openslide_get_error(). Once a slide enters an error state it is
// permanently unusable and must be closed.

type ErrOpenSlide struct {
	msg string
}

func (e *ErrOpenSlide) Error() string {
	return "openslide: " + e.msg
}
