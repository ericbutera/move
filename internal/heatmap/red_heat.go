package heatmap

import (
	"image/color"
	"math"
)

// Palette selects the colors baked into the density tile.
type Palette string

const (
	PaletteBlue    Palette = "blue"
	PaletteRedHeat Palette = "red-heat"
)

func (palette Palette) Valid() bool {
	return palette == "" || palette == PaletteBlue || palette == PaletteRedHeat
}

func redHeatColor(intensity uint8) color.NRGBA {
	stops := [...]struct {
		intensity uint8
		color     color.NRGBA
	}{
		{100, color.NRGBA{R: 120, B: 24, A: 255}},
		{155, color.NRGBA{R: 217, G: 39, B: 39, A: 255}},
		{195, color.NRGBA{R: 249, G: 120, B: 42, A: 255}},
		{225, color.NRGBA{R: 255, G: 201, B: 107, A: 255}},
		{255, color.NRGBA{R: 255, G: 248, B: 231, A: 255}},
	}
	if intensity <= stops[0].intensity {
		return stops[0].color
	}

	for index := 1; index < len(stops); index++ {
		start, end := stops[index-1], stops[index]
		if intensity <= end.intensity {
			progress := float64(intensity-start.intensity) / float64(end.intensity-start.intensity)

			return color.NRGBA{
				R: blendChannel(start.color.R, end.color.R, progress),
				G: blendChannel(start.color.G, end.color.G, progress),
				B: blendChannel(start.color.B, end.color.B, progress),
				A: 255,
			}
		}
	}

	return stops[len(stops)-1].color
}

func blendChannel(start, end uint8, progress float64) uint8 {
	return uint8(math.Round(float64(start) + (float64(end)-float64(start))*progress))
}
