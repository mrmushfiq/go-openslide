package openslide

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"strings"
)

// DeepZoomGenerator generates Deep Zoom tiles from a Slide.
// It exposes a whole slide image as a standard DZI pyramid
// consumable by web viewers like OpenSeadragon.
type DeepZoomGenerator struct {
	slide       *Slide
	tileSize    int
	overlap     int
	limitBounds bool

	// Slide dimensions we'll use for tile math
	slideW int64
	slideH int64

	// Level 0 position of the pyramid's top-left corner. Non-zero only when
	// limitBounds is set and the slide's bounds don't start at the origin.
	offsetX int64
	offsetY int64

	// Number of Deep Zoom levels
	dzLevelCount int

	// Dimensions of each DZ level in pixels
	dzLevelDimensions [][2]int64

	// Dimensions of each DZ level in tiles
	dzLevelTileCounts [][2]int64

	// Color that transparent slide regions are flattened onto
	bg [3]uint8
}

// NewDeepZoomGenerator creates a DeepZoomGenerator from a Slide.
// tileSize is the width and height of each tile in pixels (e.g. 254).
// overlap is the number of extra pixels on each edge of a tile (e.g. 1).
// limitBounds restricts the slide to the bounds properties if available.
func NewDeepZoomGenerator(s *Slide, tileSize, overlap int, limitBounds bool) (*DeepZoomGenerator, error) {
	if tileSize <= 0 {
		return nil, &ErrOpenSlide{msg: "tileSize must be positive"}
	}
	if overlap < 0 {
		return nil, &ErrOpenSlide{msg: "overlap must be non-negative"}
	}

	props, err := s.Properties()
	if err != nil {
		return nil, err
	}
	return newDeepZoomGenerator(s, props, tileSize, overlap, limitBounds)
}

// newDeepZoomGenerator builds the generator from already-read properties, so
// tests can supply bounds that the test slides don't have.
func newDeepZoomGenerator(s *Slide, props Properties, tileSize, overlap int, limitBounds bool) (*DeepZoomGenerator, error) {
	// Get the slide region we'll base the pyramid on.
	// If limitBounds is set and valid bounds properties exist, use those.
	var slideW, slideH, offsetX, offsetY int64
	var err error

	if limitBounds {
		if x, y, w, h, ok := props.GetBounds(); ok && w > 0 && h > 0 {
			offsetX, offsetY, slideW, slideH = x, y, w, h
		}
	}

	// Fall back to level 0 dimensions if no bounds available.
	if slideW == 0 || slideH == 0 {
		slideW, slideH, err = s.Level0Dimensions()
		if err != nil {
			return nil, err
		}
	}

	// Calculate the number of DZ levels.
	// DZ needs enough levels to get down to a 1x1 pixel image.
	// ceil(log2(max(w, h))) + 1
	maxDim := math.Max(float64(slideW), float64(slideH))
	dzLevelCount := int(math.Ceil(math.Log2(maxDim))) + 1

	// Calculate dimensions and tile counts for each DZ level.
	dzLevelDimensions := make([][2]int64, dzLevelCount)
	dzLevelTileCounts := make([][2]int64, dzLevelCount)

	for i := 0; i < dzLevelCount; i++ {
		// DZ level 0 is 1x1, DZ level (dzLevelCount-1) is full resolution.
		// Scale factor from full resolution to this DZ level:
		// scale = 2^(dzLevelCount - 1 - i)
		scale := math.Pow(2, float64(dzLevelCount-1-i))

		w := int64(math.Ceil(float64(slideW) / scale))
		h := int64(math.Ceil(float64(slideH) / scale))
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
		dzLevelDimensions[i] = [2]int64{w, h}

		// Number of tiles in each dimension at this DZ level.
		tilesX := int64(math.Ceil(float64(w) / float64(tileSize)))
		tilesY := int64(math.Ceil(float64(h) / float64(tileSize)))
		dzLevelTileCounts[i] = [2]int64{tilesX, tilesY}
	}

	return &DeepZoomGenerator{
		slide:             s,
		tileSize:          tileSize,
		overlap:           overlap,
		limitBounds:       limitBounds,
		slideW:            slideW,
		slideH:            slideH,
		offsetX:           offsetX,
		offsetY:           offsetY,
		dzLevelCount:      dzLevelCount,
		dzLevelDimensions: dzLevelDimensions,
		dzLevelTileCounts: dzLevelTileCounts,
		bg:                props.backgroundColor(),
	}, nil
}

// LevelCount returns the number of Deep Zoom levels.
func (dz *DeepZoomGenerator) LevelCount() int {
	return dz.dzLevelCount
}

// LevelDimensions returns the pixel dimensions of each DZ level.
// Index 0 is the smallest (1x1), last index is full resolution.
func (dz *DeepZoomGenerator) LevelDimensions() [][2]int64 {
	return dz.dzLevelDimensions
}

// TileCount returns the total number of tiles across all DZ levels.
func (dz *DeepZoomGenerator) TileCount() int64 {
	var total int64
	for _, tc := range dz.dzLevelTileCounts {
		total += tc[0] * tc[1]
	}
	return total
}

// GetDZI returns the DZI XML manifest as a string.
// format should be "jpeg" or "png".

func (dz *DeepZoomGenerator) GetDZI(format string) (string, error) {
	format = strings.ToLower(format)
	if format != "jpeg" && format != "png" {
		return "", &ErrOpenSlide{msg: fmt.Sprintf("unsupported format: %q: must be jpeg or png", format)}
	}
	// Get the full resolution dimensions — last DZ level.
	last := dz.dzLevelDimensions[dz.dzLevelCount-1]
	w, h := last[0], last[1]

	xml := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<Image xmlns="http://schemas.microsoft.com/deepzoom/2008"
       Format="%s"
       Overlap="%d"
       TileSize="%d">
    <Size Width="%d" Height="%d"/>
</Image>`, format, dz.overlap, dz.tileSize, w, h)

	return xml, nil
}

// GetTile returns the tile image at the given Deep Zoom level, column, and row.
// The tile is fully opaque: transparent slide regions are filled with the
// slide's background color (white if the slide declares none).
func (dz *DeepZoomGenerator) GetTile(level, col, row int) (*image.NRGBA, error) {
	if level < 0 || level >= dz.dzLevelCount {
		return nil, &ErrOpenSlide{msg: fmt.Sprintf("invalid DZ level %d", level)}
	}

	tileCounts := dz.dzLevelTileCounts[level]
	if int64(col) < 0 || int64(col) >= tileCounts[0] {
		return nil, &ErrOpenSlide{msg: fmt.Sprintf("invalid col %d for DZ level %d", col, level)}
	}
	if int64(row) < 0 || int64(row) >= tileCounts[1] {
		return nil, &ErrOpenSlide{msg: fmt.Sprintf("invalid row %d for DZ level %d", row, level)}
	}

	// Step 1: figure out the scale factor from full resolution to this DZ level.
	// DZ level (dzLevelCount-1) is full res (scale=1), level 0 is smallest.
	scale := math.Pow(2, float64(dz.dzLevelCount-1-level))

	// Step 2: find the best OpenSlide level to read from for this scale.
	osLevel, err := dz.slide.BestLevelForDownsample(scale)
	if err != nil {
		return nil, err
	}

	// Step 3: get the downsample factor of that OpenSlide level.
	// This tells us the relationship between OpenSlide level coords
	// and level 0 coords.
	osDownsample, err := dz.slide.LevelDownsample(osLevel)
	if err != nil {
		return nil, err
	}

	// Step 4: calculate the tile region in level 0 coordinates.
	// The tile starts at (col * tileSize, row * tileSize) in DZ level coords.
	// We add overlap pixels on each edge (but clamp to slide bounds).
	dzLevelDims := dz.dzLevelDimensions[level]

	// Tile bounds in DZ level pixel coordinates (with overlap).
	tileX := int64(col*dz.tileSize) - int64(dz.overlap)
	tileY := int64(row*dz.tileSize) - int64(dz.overlap)
	tileW := int64(dz.tileSize) + 2*int64(dz.overlap)
	tileH := int64(dz.tileSize) + 2*int64(dz.overlap)

	// Clamp to DZ level bounds.
	if tileX < 0 {
		tileW += tileX // shrink width by the overhang
		tileX = 0
	}
	if tileY < 0 {
		tileH += tileY
		tileY = 0
	}
	if tileX+tileW > dzLevelDims[0] {
		tileW = dzLevelDims[0] - tileX
	}
	if tileY+tileH > dzLevelDims[1] {
		tileH = dzLevelDims[1] - tileY
	}

	// Step 5: convert DZ level coordinates to level 0 coordinates.
	// DZ level coords × scale + bounds offset = level 0 coords
	x0 := dz.offsetX + int64(math.Round(float64(tileX)*scale))
	y0 := dz.offsetY + int64(math.Round(float64(tileY)*scale))

	// Step 6: convert level 0 region size to OpenSlide level size.
	// At osLevel with osDownsample, we need to read more pixels to
	// produce tileW×tileH output pixels.
	readW := int64(math.Round(float64(tileW) * scale / osDownsample))
	readH := int64(math.Round(float64(tileH) * scale / osDownsample))

	if readW <= 0 || readH <= 0 {
		return nil, &ErrOpenSlide{msg: "computed tile read dimensions are zero"}
	}

	// Step 7: read the region from the slide.
	img, err := dz.slide.ReadRegion(x0, y0, osLevel, readW, readH)
	if err != nil {
		return nil, err
	}

	// Step 8: flatten transparent regions onto the slide background color,
	// so they don't encode as black.
	compositeOnto(img, dz.bg)

	// Step 9: if the read dimensions differ from the desired tile dimensions
	// (lower DZ level than the OpenSlide level, or rounding), resize to
	// tileW×tileH by area averaging.
	if int64(img.Bounds().Dx()) != tileW || int64(img.Bounds().Dy()) != tileH {
		img = resizeArea(img, int(tileW), int(tileH))
	}

	return img, nil
}

// EncodeTile encodes a tile image to JPEG or PNG bytes.
// format should be "jpeg" or "png".
func (dz *DeepZoomGenerator) EncodeTile(img *image.NRGBA, format string) ([]byte, error) {
	var buf bytes.Buffer

	switch strings.ToLower(format) {
	case "jpeg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 75}); err != nil {
			return nil, err
		}
	case "png":
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
	default:
		return nil, &ErrOpenSlide{msg: fmt.Sprintf("unsupported format %q", format)}
	}

	return buf.Bytes(), nil
}
