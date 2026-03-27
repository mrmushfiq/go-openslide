package openslide

/*
#cgo pkg-config: openslide
#include <openslide.h>
#include <stdlib.h>
*/
import "C"
import "unsafe"

// DetectVendor checks if a file is a recognized slide format and returns
// the vendor name, or an empty string if the format is not recognized.
func DetectVendor(filename string) (string, error) {
	cpath := C.CString(filename)
	defer C.free(unsafe.Pointer(cpath))

	vendor := C.openslide_detect_vendor(cpath)
	if vendor == nil {
		return "", nil
	}
	return C.GoString(vendor), nil
}

// Version returns the OpenSlide library version string.
func Version() string {
	return C.GoString(C.openslide_get_version())
}
