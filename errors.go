package openslide

import "errors"

// ErrSlideClosed is returned when an operation is attempted on a closed Slide.
var ErrSlideClosed = errors.New("openslide: slide is closed")

// ErrUnsupportedFormat is returned when OpenSlide cannot open the file.
var ErrUnsupportedFormat = errors.New("openslide: unsupported format")

// ErrOpenSlide wraps an error string returned by the OpenSlide C library.
type ErrOpenSlide struct {
	msg string
}

func (e *ErrOpenSlide) Error() string {
	return "openslide: " + e.msg
}
