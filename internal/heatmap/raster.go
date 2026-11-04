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

// Raster counts each activity once at a pixel, independently of laps and sample density.
type Raster struct{ counts []uint16 }

func NewRaster() *Raster { return &Raster{counts: make([]uint16, TileSize*TileSize)} }

func (raster *Raster) Add(lines [][][]float64, bounds [4]float64) {
	touched := make(map[int]bool)

	for _, line := range lines {
		for index := 1; index < len(line); index++ {
			x0, y0 := pixel(line[index-1], bounds)
			x1, y1 := pixel(line[index], bounds)
			trace(x0, y0, x1, y1, touched)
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

func trace(x0, y0, x1, y1 int, touched map[int]bool) {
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
		if x0 >= 0 && x0 < TileSize && y0 >= 0 && y0 < TileSize {
			touched[y0*TileSize+x0] = true
		}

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

func (raster *Raster) PNG() ([]byte, error) {
	output := image.NewNRGBA(image.Rect(0, 0, TileSize, TileSize))
	for index, count := range raster.counts {
		output.SetNRGBA(index%TileSize, index/TileSize, color.NRGBA{R: 0, G: 96, B: 223, A: alpha(count)})
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, output); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func alpha(count uint16) uint8 {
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

func TileBounds(z, x, y int) [4]float64 {
	const half = 20037508.342789244

	width := 2 * half / math.Exp2(float64(z))
	west, north := -half+float64(x)*width, half-float64(y)*width

	return [4]float64{west, north - width, west + width, north}
}
