package openslide

// Properties is a map of slide metadata key-value pairs returned by
// Properties(). Keys use the OpenSlide property naming convention, e.g.
// "openslide.vendor", "openslide.mpp-x", "openslide.objective-power".
type Properties map[string]string

// AssociatedImage represents a named image embedded in a slide file,
// such as a label photograph, macro image, or thumbnail.
// Use Slide.AssociatedImageNames to list available images and
// Slide.ReadAssociatedImage to read one.
type AssociatedImage struct {
	Name   string
	Width  int64
	Height int64
}
