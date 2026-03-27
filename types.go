package openslide

// Properties is a map of slide metadata key-value pairs.
type Properties map[string]string

// AssociatedImage represents a named image embedded in a slide file,
// such as a label, macro, or thumbnail.
type AssociatedImage struct {
	Name   string
	Width  int64
	Height int64
}
