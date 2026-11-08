// Package heatmap renders private saved contributions using distinct-activity coverage.
package heatmap

import (
	"bytes"
	"image"
	"image/png"
	"math"
)

const TileSize = 512

const coverageSteps = 32

// Raster counts each activity once at a pixel, independently of laps and sample density.
// Reusable coverage buffers avoid allocating a hash table for every activity.
type Raster struct {
	strokeRadius   float64
	coverageRadius float64

	counts   []uint16
	coverage []uint8
	outline  []uint8
	activity []uint8
	touched  []int
}

func NewRaster(zoom int) *Raster {
	radius := strokeRadius(zoom)

	return &Raster{
		strokeRadius:   radius,
		coverageRadius: radius + 1.5,
		counts:         make([]uint16, TileSize*TileSize),
		coverage:       make([]uint8, TileSize*TileSize),
		outline:        make([]uint8, TileSize*TileSize),
		activity:       make([]uint8, TileSize*TileSize),
	}
}

func (raster *Raster) Add(lines [][][]float64, bounds [4]float64) {
	for _, line := range lines {
		for index := 1; index < len(line); index++ {
			start, end := pixel(line[index-1], bounds), pixel(line[index], bounds)
			raster.trace(start, end)
		}
	}

	for _, index := range raster.touched {
		if raster.counts[index] < 65535 {
			raster.counts[index]++
		}

		raster.coverage[index] = max(raster.coverage[index], raster.activity[index])
		raster.activity[index] = 0
	}

	raster.touched = raster.touched[:0]
}

func pixel(point []float64, bounds [4]float64) pixelPoint {
	return pixelPoint{
		x: (point[0] - bounds[0]) / (bounds[2] - bounds[0]) * TileSize,
		y: (bounds[3] - point[1]) / (bounds[3] - bounds[1]) * TileSize,
	}
}

func (raster *Raster) PNG(emphasis int, palette Palette) ([]byte, error) {
	output := image.NewPaletted(image.Rect(0, 0, TileSize, TileSize), coveragePalette(emphasis, palette))

	for index, count := range raster.counts {
		coverage := raster.coverage[index]
		if coverage == 0 {
			output.Pix[index] = raster.outline[index]

			continue
		}

		output.Pix[index] = uint8(coverageSteps*(1+frequencyBand(count))) + coverage
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, output); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func alpha(count uint16, emphasis int) uint8 {
	opacity := int(frequencyAlpha(count))
	if emphasis < 0 {
		opacity = 355 - opacity
		emphasis = -emphasis
	}

	return uint8(255 + (opacity-255)*emphasis/100)
}

func frequencyAlpha(count uint16) uint8 {
	if count == 0 {
		return 0
	}

	return [...]uint8{100, 155, 195, 225, 255}[frequencyBand(count)]
}

func frequencyBand(count uint16) int {
	switch {
	case count <= 1:
		return 0
	case count < 5:
		return 1
	case count < 10:
		return 2
	case count < 25:
		return 3
	default:
		return 4
	}
}

// Strokes grow from 1px at zoom 12 to 2.5px at zoom 18; wider views retain a visible core.
func strokeRadius(zoom int) float64 {
	return 0.5 + float64(min(18, max(12, zoom))-12)/8
}

// TileBuffer retains neighboring strokes, casing and their soft edges across tile boundaries.
func TileBuffer(zoom int, bounds [4]float64) float64 {
	return (bounds[2] - bounds[0]) / TileSize * (strokeRadius(zoom) + 1.5)
}

func TileBounds(z, x, y int) [4]float64 {
	const half = 20037508.342789244

	width := 2 * half / math.Exp2(float64(z))
	west, north := -half+float64(x)*width, half-float64(y)*width

	return [4]float64{west, north - width, west + width, north}
}
