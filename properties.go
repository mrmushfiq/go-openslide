package openslide

import "strconv"

const (
	// PropertyVendor is the vendor identification string.
	PropertyVendor = "openslide.vendor"

	// PropertyComment is the slide comment if available.
	PropertyComment = "openslide.comment"

	// PropertyMPPX is the microns per pixel in the X dimension.
	PropertyMPPX = "openslide.mpp-x"

	// PropertyMPPY is the microns per pixel in the Y dimension.
	PropertyMPPY = "openslide.mpp-y"

	// PropertyObjectivePower is the objective power of the scanner lens.
	PropertyObjectivePower = "openslide.objective-power"

	// PropertyBoundsX is the X coordinate of the non-empty slide region.
	PropertyBoundsX = "openslide.bounds-x"

	// PropertyBoundsY is the Y coordinate of the non-empty slide region.
	PropertyBoundsY = "openslide.bounds-y"

	// PropertyBoundsWidth is the width of the non-empty slide region.
	PropertyBoundsWidth = "openslide.bounds-width"

	// PropertyBoundsHeight is the height of the non-empty slide region.
	PropertyBoundsHeight = "openslide.bounds-height"
)

// GetMPP returns the microns per pixel in X and Y dimensions.
// ok is false if the properties are not available.
func (p Properties) GetMPP() (mppX, mppY float64, ok bool) {
	xStr, hasX := p[PropertyMPPX]
	yStr, hasY := p[PropertyMPPY]
	if !hasX || !hasY {
		return 0, 0, false
	}

	mppX, err := strconv.ParseFloat(xStr, 64)
	if err != nil {
		return 0, 0, false
	}

	mppY, err = strconv.ParseFloat(yStr, 64)
	if err != nil {
		return 0, 0, false
	}

	return mppX, mppY, true
}

// GetObjectivePower returns the objective power of the scanner lens.
// ok is false if the property is not available.
func (p Properties) GetObjectivePower() (float64, bool) {
	str, ok := p[PropertyObjectivePower]
	if !ok {
		return 0, false
	}

	val, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return 0, false
	}

	return val, true
}

// GetBounds returns the bounding rectangle of the non-empty slide region
// in level 0 coordinates. ok is false if bounds are not available.
func (p Properties) GetBounds() (x, y, w, h int64, ok bool) {
	parse := func(key string) (int64, bool) {
		str, exists := p[key]
		if !exists {
			return 0, false
		}
		val, err := strconv.ParseInt(str, 10, 64)
		if err != nil {
			return 0, false
		}
		return val, true
	}

	x, okX := parse(PropertyBoundsX)
	y, okY := parse(PropertyBoundsY)
	w, okW := parse(PropertyBoundsWidth)
	h, okH := parse(PropertyBoundsHeight)

	if !okX || !okY || !okW || !okH {
		return 0, 0, 0, 0, false
	}

	return x, y, w, h, true
}

// GetVendor returns the vendor identification string.
func (p Properties) GetVendor() string {
	return p[PropertyVendor]
}

// GetComment returns the slide comment if available.
func (p Properties) GetComment() string {
	return p[PropertyComment]
}
