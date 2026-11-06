// Package heatmap renders private saved contributions using distinct-activity coverage.
package heatmap

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

const TileSize = 512

const (
	strokeRadius  = 1
	outlineRadius = strokeRadius + 1
)

// Raster counts each activity once at a pixel, independently of laps and sample density.
type Raster struct {
	counts  []uint16
	outline []bool
}

func NewRaster() *Raster {
	return &Raster{counts: make([]uint16, TileSize*TileSize), outline: make([]bool, TileSize*TileSize)}
}

func (raster *Raster) Add(lines [][][]float64, bounds [4]float64) {
	touched := make(map[int]bool)

	for _, line := range lines {
		for index := 1; index < len(line); index++ {
			x0, y0 := pixel(line[index-1], bounds)
			x1, y1 := pixel(line[index], bounds)
			raster.trace(x0, y0, x1, y1, touched)
		}
	}

	for index := range touched {
		if raster.counts[index] < 65535 {
			raster.counts[index]++
		}
	}
}

func pixel(point []float64, bounds [4]float64) (int, int) {
	x := (point[0] - bounds[0]) / (bounds[2] - bounds[0]) * TileSize
	y := (bounds[3] - point[1]) / (bounds[3] - bounds[1]) * TileSize

	return int(math.Round(x)), int(math.Round(y))
}

func (raster *Raster) stroke(x, y int, touched map[int]bool) {
	for dy := -outlineRadius; dy <= outlineRadius; dy++ {
		for dx := -outlineRadius; dx <= outlineRadius; dx++ {
			distance := dx*dx + dy*dy
			if distance > outlineRadius*outlineRadius {
				continue
			}

			px, py := x+dx, y+dy
			if px < 0 || px >= TileSize || py < 0 || py >= TileSize {
				continue
			}

			index := py*TileSize + px
			raster.outline[index] = true

			if distance <= strokeRadius*strokeRadius {
				touched[index] = true
			}
		}
	}
}

func (raster *Raster) trace(x0, y0, x1, y1 int, touched map[int]bool) {
	dx, dy := int(math.Abs(float64(x1-x0))), -int(math.Abs(float64(y1-y0)))

	sx, sy := -1, -1
	if x0 < x1 {
		sx = 1
	}

	if y0 < y1 {
		sy = 1
	}

	delta := dx + dy

	for {
		raster.stroke(x0, y0, touched)

		if x0 == x1 && y0 == y1 {
			return
		}

		twice := 2 * delta
		if twice >= dy {
			delta += dy
			x0 += sx
		}

		if twice <= dx {
			delta += dx
			y0 += sy
		}
	}
}

func (raster *Raster) PNG(emphasis int) ([]byte, error) {
	output := image.NewNRGBA(image.Rect(0, 0, TileSize, TileSize))
	for index := range raster.counts {
		output.SetNRGBA(index%TileSize, index/TileSize, raster.color(index, emphasis))
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, output); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// All colored coverage is composited above the shared casing, including crossings.
func (raster *Raster) color(index, emphasis int) color.NRGBA {
	if count := raster.counts[index]; count > 0 {
		return color.NRGBA{R: 0, G: 96, B: 223, A: alpha(count, emphasis)}
	}

	if raster.outline[index] {
		return color.NRGBA{R: 255, G: 255, B: 255, A: 220}
	}

	return color.NRGBA{}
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
	switch {
	case count == 0:
		return 0
	case count == 1:
		return 100
	case count < 5:
		return 155
	case count < 10:
		return 195
	case count < 25:
		return 225
	default:
		return 255
	}
}

// TileBuffer retains neighboring strokes and casing across tile edges.
func TileBuffer(bounds [4]float64) float64 {
	return (bounds[2] - bounds[0]) / TileSize * outlineRadius
}

func TileBounds(z, x, y int) [4]float64 {
	const half = 20037508.342789244

	width := 2 * half / math.Exp2(float64(z))
	west, north := -half+float64(x)*width, half-float64(y)*width

	return [4]float64{west, north - width, west + width, north}
}
