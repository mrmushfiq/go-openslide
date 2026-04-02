// Package openslide provides Go bindings for the OpenSlide C library,
// which reads whole slide images (WSI) used in digital pathology.
// It supports OpenSlide 4.0.0 and above, including ICC color profiles,
// tile cache management, and the Deep Zoom tile format.
//
// Basic usage:
//
//	slide, err := openslide.Open("tumor_001.svs")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer slide.Close()
//
//	// Slide dimensions and levels
//	w, h, _ := slide.Level0Dimensions()
//	fmt.Printf("Slide: %d × %d pixels\n", w, h)
//
//	count, _ := slide.LevelCount()
//	fmt.Printf("Levels: %d\n", count)
//
//	for i := int32(0); i < count; i++ {
//	    lw, lh, _ := slide.LevelDimensions(i)
//	    ds, _     := slide.LevelDownsample(i)
//	    fmt.Printf("  level %d: %d × %d (downsample %.1f)\n", i, lw, lh, ds)
//	}
//
//	// Slide metadata
//	props, _ := slide.Properties()
//	fmt.Printf("Vendor: %s\n", props.GetVendor())
//	if mppX, mppY, ok := props.GetMPP(); ok {
//	    fmt.Printf("MPP: x=%.4f y=%.4f\n", mppX, mppY)
//	}
//
//	// Read a 512×512 region from level 0 and save as PNG
//	region, _ := slide.ReadRegion(0, 0, 0, 512, 512)
//	f, _ := os.Create("region.png")
//	defer f.Close()
//	png.Encode(f, region)
//
//	// Deep Zoom tiles for web viewers like OpenSeadragon
//	dz, _ := openslide.NewDeepZoomGenerator(slide, 254, 1, true)
//	fmt.Println(dz.GetDZI("jpeg"))
//	tile, _ := dz.GetTile(dz.LevelCount()-1, 0, 0)
//	data, _ := dz.EncodeTile(tile, "jpeg")
//	_ = data // serve via HTTP

package openslide

/*
#cgo pkg-config: openslide
#include <openslide.h>
#include <stdlib.h>
*/
import "C"
