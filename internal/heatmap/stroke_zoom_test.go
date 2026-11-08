package heatmap_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ericbutera/move/internal/heatmap"
	"github.com/stretchr/testify/require"
)

func coloredStrokeWidth(t *testing.T, output image.Image) float64 {
	t.Helper()

	width := 0.0

	for y := range heatmap.TileSize {
		pixel, ok := color.NRGBAModel.Convert(output.At(15, y)).(color.NRGBA)
		require.True(t, ok)

		width += float64(pixel.A) * float64(255-pixel.R) / (255 * 255)
	}

	return width
}

func TestStrokeWidthShrinksWithTileZoomAndKeepsAnOpaqueCore(t *testing.T) {
	t.Parallel()

	for _, sample := range []struct {
		zoom  int
		width float64
	}{{0, 1}, {10, 1}, {12, 1}, {13, 1.25}, {14, 1.5}, {16, 2}, {18, 2.5}, {20, 2.5}} {
		for _, y := range []float64{12, 12.25} {
			raster := heatmap.NewRaster(sample.zoom)
			raster.Add(pixelLine([2]float64{10, y}, [2]float64{20, y}), [4]float64{0, 0, 512, 512})
			output := rasterImage(t, raster, 0)

			require.InDelta(t, sample.width, coloredStrokeWidth(t, output), 0.02, "zoom %d, y %g", sample.zoom, y)

			if y == 12 {
				require.Equal(t, color.NRGBA{G: 96, B: 223, A: 255}, output.At(15, 12), "zoom %d", sample.zoom)
			}

			bounds := heatmap.TileBounds(sample.zoom, 0, 0)
			pixelSize := (bounds[2] - bounds[0]) / heatmap.TileSize
			require.InDelta(t, (sample.width/2+1.5)*pixelSize, heatmap.TileBuffer(sample.zoom, bounds), 1e-8)
		}
	}
}

func TestZoomedOutRoutesStaySeparateInSparseAndDenseHistory(t *testing.T) {
	t.Parallel()

	lines := append(
		pixelLine([2]float64{10, 12.5}, [2]float64{20, 12.5}),
		pixelLine([2]float64{10, 15.5}, [2]float64{20, 15.5})...,
	)

	for _, count := range []int{1, 25} {
		for _, zoom := range []int{12, 14} {
			raster := heatmap.NewRaster(zoom)
			for range count {
				raster.Add(lines, [4]float64{0, 0, 512, 512})
			}

			for _, emphasis := range []int{-100, 0, 100} {
				output := rasterImage(t, raster, emphasis)
				red, green, blue, opacity := output.At(15, 14).RGBA()
				require.Equal(t, []uint32{opacity, opacity, opacity}, []uint32{red, green, blue},
					"gap stays white at zoom %d, count %d, emphasis %d", zoom, count, emphasis)
				require.Positive(t, opacity)
			}
		}
	}
}
