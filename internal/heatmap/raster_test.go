package heatmap_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/ericbutera/move/internal/heatmap"
	"github.com/stretchr/testify/require"
)

func rasterImage(t *testing.T, raster *heatmap.Raster, emphasis int) image.Image {
	t.Helper()

	data, err := raster.PNG(emphasis)
	require.NoError(t, err)

	output, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)

	return output
}

func TestCoverageCountsEachActivityOnceEvenWhenItRepeatsThePath(t *testing.T) {
	t.Parallel()

	raster := heatmap.NewRaster()
	line := [][]float64{{10, 500}, {20, 500}}
	raster.Add([][][]float64{line, line}, [4]float64{0, 0, 512, 512})
	output := rasterImage(t, raster, 100)
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 100}, output.At(15, 12))

	raster.Add([][][]float64{line}, [4]float64{0, 0, 512, 512})
	output = rasterImage(t, raster, 100)
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 155}, output.At(15, 12))
	require.Equal(t, output.At(15, 12), output.At(15, 13), "the colored stroke is three pixels wide")
	require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 220}, output.At(15, 14))
	require.Equal(t, color.NRGBA{}, output.At(15, 15), "the casing is only one pixel wide")
}

func TestCasingNeverCoversAnotherActivityAtACrossing(t *testing.T) {
	t.Parallel()

	for _, reverse := range []bool{false, true} {
		raster := heatmap.NewRaster()

		lines := [][][]float64{{{10, 500}, {20, 500}}, {{15, 507}, {15, 490}}}
		if reverse {
			lines[0], lines[1] = lines[1], lines[0]
		}

		for _, line := range lines {
			raster.Add([][][]float64{line}, [4]float64{0, 0, 512, 512})
		}

		output := rasterImage(t, raster, 100)
		require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 155}, output.At(15, 12))
		require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 100}, output.At(17, 12))
		require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 100}, output.At(15, 10))
		require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 220}, output.At(17, 10))
	}
}

func TestDensityPreservesTheOriginalOpacityBands(t *testing.T) {
	t.Parallel()

	for _, sample := range []struct {
		count int
		alpha uint8
	}{{0, 0}, {1, 100}, {2, 155}, {4, 155}, {5, 195}, {9, 195}, {10, 225}, {24, 225}, {25, 255}, {1000, 255}} {
		raster := heatmap.NewRaster()
		for range sample.count {
			raster.Add([][][]float64{{{10, 500}, {20, 500}}}, [4]float64{0, 0, 512, 512})
		}

		_, _, _, alpha := rasterImage(t, raster, 100).At(15, 12).RGBA()
		require.Equal(t, uint32(sample.alpha)*257, alpha, "activity count: %d", sample.count)
	}
}

func TestNeighboringCoverageSuppliesTheStrokeAndCasingAtTileEdges(t *testing.T) {
	t.Parallel()

	raster := heatmap.NewRaster()
	raster.Add([][][]float64{{{-1, 500}, {-1, 490}}, {{512, 500}, {512, 490}}}, [4]float64{0, 0, 512, 512})
	output := rasterImage(t, raster, 100)
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 100}, output.At(0, 15))
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 100}, output.At(511, 15))
	require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 220}, output.At(1, 15))
	require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 220}, output.At(510, 15))
}

func TestNeighboringTileBoundsMeetExactly(t *testing.T) {
	t.Parallel()

	left, right := heatmap.TileBounds(14, 8191, 8192), heatmap.TileBounds(14, 8192, 8192)
	require.InDelta(t, left[2], right[0], 1e-8)
	require.InDelta(t, left[1], right[1], 1e-8)
	require.InDelta(t, (left[2]-left[0])*2/heatmap.TileSize, heatmap.TileBuffer(left), 1e-8)
}

func TestEmphasisBlendsRareEqualAndFrequentPathsWithoutChangingTheCasing(t *testing.T) {
	t.Parallel()

	for _, sample := range []struct {
		emphasis int
		count    int
		alpha    uint8
	}{
		{-100, 1, 255},
		{-100, 25, 100},
		{0, 1, 255},
		{0, 25, 255},
		{100, 1, 100},
		{100, 25, 255},
		{50, 1, 178},
		{-50, 25, 178},
	} {
		raster := heatmap.NewRaster()
		for range sample.count {
			raster.Add([][][]float64{{{10, 500}, {20, 500}}}, [4]float64{0, 0, 512, 512})
		}

		output := rasterImage(t, raster, sample.emphasis)
		require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: sample.alpha}, output.At(15, 12))
		require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 220}, output.At(15, 14))
		require.Equal(t, color.NRGBA{}, output.At(15, 15), "emphasis never paints empty pixels")
	}
}
