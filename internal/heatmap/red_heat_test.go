package heatmap_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ericbutera/move/internal/heatmap"
	"github.com/stretchr/testify/require"
)

func redHeatImage(t *testing.T, raster *heatmap.Raster, emphasis int) image.Image {
	t.Helper()

	data, err := raster.PNG(emphasis, heatmap.PaletteRedHeat)
	require.NoError(t, err)

	return decodeRasterImage(t, data)
}

func TestRedHeatMapsFrequencyFromDarkRedToNearWhite(t *testing.T) {
	t.Parallel()

	for _, sample := range []struct {
		count int
		color color.NRGBA
	}{
		{1, color.NRGBA{R: 120, B: 24, A: 255}},
		{2, color.NRGBA{R: 217, G: 39, B: 39, A: 255}},
		{5, color.NRGBA{R: 249, G: 120, B: 42, A: 255}},
		{10, color.NRGBA{R: 255, G: 201, B: 107, A: 255}},
		{25, color.NRGBA{R: 255, G: 248, B: 231, A: 255}},
	} {
		raster := heatmap.NewRaster(18)
		for range sample.count {
			raster.Add(pixelLine([2]float64{10, 12}, [2]float64{20, 12}), [4]float64{0, 0, 512, 512})
		}

		output := redHeatImage(t, raster, 100)
		require.Equal(t, sample.color, output.At(15, 12), "count %d", sample.count)

		red, green, blue, opacity := output.At(15, 14).RGBA()
		require.Greater(t, red, green, "the shared dark red casing keeps pale routes visible")
		require.Greater(t, red, blue)
		require.Equal(t, uint32(165*257), opacity)
		require.Equal(t, color.NRGBA{}, output.At(15, 15))
	}
}

func TestRedHeatEmphasisReversesOrEqualizesTheGradient(t *testing.T) {
	t.Parallel()

	raster := heatmap.NewRaster(18)
	for range 25 {
		raster.Add(pixelLine([2]float64{10, 12}, [2]float64{20, 12}), [4]float64{0, 0, 512, 512})
	}

	for _, sample := range []struct {
		emphasis int
		color    color.NRGBA
	}{
		{-100, color.NRGBA{R: 120, B: 24, A: 255}},
		{-50, color.NRGBA{R: 235, G: 86, B: 41, A: 255}},
		{0, color.NRGBA{R: 255, G: 248, B: 231, A: 255}},
		{100, color.NRGBA{R: 255, G: 248, B: 231, A: 255}},
	} {
		output := redHeatImage(t, raster, sample.emphasis)
		require.Equal(t, sample.color, output.At(15, 12))
	}

	repeated := heatmap.NewRaster(18)
	line := pixelLine([2]float64{10, 12}, [2]float64{20, 12})
	repeated.Add(append(line, line...), [4]float64{0, 0, 512, 512})
	require.Equal(t, color.NRGBA{R: 120, B: 24, A: 255}, redHeatImage(t, repeated, 100).At(15, 12))
	require.Equal(t, color.NRGBA{R: 255, G: 248, B: 231, A: 255}, redHeatImage(t, repeated, 0).At(15, 12))
}
