// Package openslide provides Go bindings for the OpenSlide C library,
// which reads whole slide images (WSI) used in digital pathology.
package openslide

/*
#cgo pkg-config: openslide
#include <openslide.h>
#include <stdlib.h>
*/
import "C"
