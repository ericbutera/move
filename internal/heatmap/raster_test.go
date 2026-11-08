package heatmap_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	"github.com/ericbutera/move/internal/heatmap"
	"github.com/stretchr/testify/require"
)

func rasterImage(t *testing.T, raster *heatmap.Raster, emphasis int) image.Image {
	t.Helper()

	data, err := raster.PNG(emphasis, heatmap.PaletteBlue)
	require.NoError(t, err)

	return decodeRasterImage(t, data)
}

func decodeRasterImage(t *testing.T, data []byte) image.Image {
	t.Helper()

	output, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)

	normalized := image.NewNRGBA(output.Bounds())
	draw.Draw(normalized, normalized.Bounds(), output, image.Point{}, draw.Src)

	return normalized
}

func TestCoverageCountsEachActivityOnceEvenWhenItRepeatsThePath(t *testing.T) {
	t.Parallel()

	raster := heatmap.NewRaster(18)
	line := [][]float64{{10, 500}, {20, 500}}
	raster.Add([][][]float64{line, line}, [4]float64{0, 0, 512, 512})
	output := rasterImage(t, raster, 100)
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 100}, output.At(15, 12))

	raster.Add([][][]float64{line}, [4]float64{0, 0, 512, 512})
	output = rasterImage(t, raster, 100)
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 155}, output.At(15, 12))
	require.Equal(t, color.NRGBA{R: 81, G: 147, B: 233, A: 171}, output.At(15, 13), "the narrower edge blends ink and casing")
	require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 165}, output.At(15, 14))
	require.Equal(t, color.NRGBA{}, output.At(15, 15), "the casing is only one pixel wide")
}

func TestCasingNeverCoversAnotherActivityAtACrossing(t *testing.T) {
	t.Parallel()

	for _, reverse := range []bool{false, true} {
		raster := heatmap.NewRaster(18)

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
		require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 165}, output.At(17, 10))
	}
}

func TestDensityPreservesTheOriginalOpacityBands(t *testing.T) {
	t.Parallel()

	for _, sample := range []struct {
		count int
		alpha uint8
	}{{0, 0}, {1, 100}, {2, 155}, {4, 155}, {5, 195}, {9, 195}, {10, 225}, {24, 225}, {25, 255}, {1000, 255}} {
		raster := heatmap.NewRaster(18)
		for range sample.count {
			raster.Add([][][]float64{{{10, 500}, {20, 500}}}, [4]float64{0, 0, 512, 512})
		}

		_, _, _, alpha := rasterImage(t, raster, 100).At(15, 12).RGBA()
		require.Equal(t, uint32(sample.alpha)*257, alpha, "activity count: %d", sample.count)
	}
}

func TestNeighboringCoverageSuppliesTheStrokeAndCasingAtTileEdges(t *testing.T) {
	t.Parallel()

	raster := heatmap.NewRaster(18)
	raster.Add([][][]float64{{{-1, 500}, {-1, 490}}, {{512, 500}, {512, 490}}}, [4]float64{0, 0, 512, 512})
	output := rasterImage(t, raster, 100)
	require.Equal(t, color.NRGBA{R: 107, G: 163, B: 236, A: 130}, output.At(0, 15))
	require.Equal(t, color.NRGBA{R: 107, G: 163, B: 236, A: 130}, output.At(511, 15))
	require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 165}, output.At(1, 15))
	require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 165}, output.At(510, 15))
}

func TestNeighboringTileBoundsMeetExactly(t *testing.T) {
	t.Parallel()

	left, right := heatmap.TileBounds(14, 8191, 8192), heatmap.TileBounds(14, 8192, 8192)
	require.InDelta(t, left[2], right[0], 1e-8)
	require.InDelta(t, left[1], right[1], 1e-8)
	require.InDelta(t, (left[2]-left[0])*2.25/heatmap.TileSize, heatmap.TileBuffer(14, left), 1e-8)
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
		raster := heatmap.NewRaster(18)
		for range sample.count {
			raster.Add([][][]float64{{{10, 500}, {20, 500}}}, [4]float64{0, 0, 512, 512})
		}

		output := rasterImage(t, raster, sample.emphasis)
		require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: sample.alpha}, output.At(15, 12))
		require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 165}, output.At(15, 14))
		require.Equal(t, color.NRGBA{}, output.At(15, 15), "emphasis never paints empty pixels")
	}
}

func pixelLine(points ...[2]float64) [][][]float64 {
	line := make([][]float64, len(points))
	for index, point := range points {
		line[index] = []float64{point[0], heatmap.TileSize - point[1]}
	}

	return [][][]float64{line}
}

func TestFractionalPositionProducesSoftEdgesWithoutFadingTheCore(t *testing.T) {
	t.Parallel()

	raster := heatmap.NewRaster(18)
	raster.Add(pixelLine([2]float64{10, 12.25}, [2]float64{20, 12.25}), [4]float64{0, 0, 512, 512})
	output := rasterImage(t, raster, 100)
	require.Equal(t, color.NRGBA{G: 96, B: 223, A: 100}, output.At(15, 12))
	require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 220}, output.At(15, 14))
	require.Equal(t, color.NRGBA{}, output.At(15, 15))

	edge, ok := color.NRGBAModel.Convert(output.At(15, 11)).(color.NRGBA)
	require.True(t, ok)
	require.Positive(t, edge.R, "the casing remains behind the partially covered edge")
	require.Less(t, edge.R, uint8(255), "the colored edge remains visible above the casing")
}

func TestSmoothCoverageIsIndependentOfLapsAndDirection(t *testing.T) {
	t.Parallel()

	for _, end := range [][2]float64{{440.3, 90.4}, {440.3, 250.4}, {440.3, 440.4}, {250.3, 440.4}, {90.3, 440.4}, {70.3, 440.4}} {
		start := [2]float64{70.3, 70.4}
		line := pixelLine(start, end)
		single := heatmap.NewRaster(18)
		single.Add(line, [4]float64{0, 0, 512, 512})

		repeated := heatmap.NewRaster(18)
		repeated.Add(append(line, pixelLine(end, start)...), [4]float64{0, 0, 512, 512})
		require.Equal(t, rasterImage(t, single, 100), rasterImage(t, repeated, 100))
	}
}

func TestShortAndZeroLengthSegmentsRetainRoundCaps(t *testing.T) {
	t.Parallel()

	for _, end := range [][2]float64{{15.2, 12.2}, {15.25, 12.25}} {
		raster := heatmap.NewRaster(18)
		raster.Add(pixelLine([2]float64{15.2, 12.2}, end), [4]float64{0, 0, 512, 512})
		output := rasterImage(t, raster, 100)
		require.Equal(t, color.NRGBA{G: 96, B: 223, A: 100}, output.At(15, 12))
		require.NotEqual(t, color.NRGBA{}, output.At(17, 12))
		require.Equal(t, color.NRGBA{}, output.At(19, 12))
	}
}

func TestSoftCasingIsClippedSafelyAtEveryTileEdge(t *testing.T) {
	t.Parallel()

	for _, line := range [][][][]float64{
		pixelLine([2]float64{-2.5, 10}, [2]float64{-2.5, 20}),
		pixelLine([2]float64{513.5, 10}, [2]float64{513.5, 20}),
		pixelLine([2]float64{10, -2.5}, [2]float64{20, -2.5}),
		pixelLine([2]float64{10, 513.5}, [2]float64{20, 513.5}),
	} {
		raster := heatmap.NewRaster(18)
		raster.Add(line, [4]float64{0, 0, 512, 512})
		output := rasterImage(t, raster, 100)
		total := uint64(0)

		for _, point := range []image.Point{{X: 0, Y: 15}, {X: 511, Y: 15}, {X: 15, Y: 0}, {X: 15, Y: 511}} {
			_, _, _, opacity := output.At(point.X, point.Y).RGBA()
			total += uint64(opacity)
		}

		require.Equal(t, uint64(55*257), total, "neighboring geometry supplies fractional edge coverage")
	}
}

func TestSubpixelCoverageIsContinuousAcrossAdjacentTiles(t *testing.T) {
	t.Parallel()

	for _, zoom := range []int{12, 14, 16, 18} {
		requireContinuousTileEdges(t, zoom)
	}
}

func requireContinuousTileEdges(t *testing.T, zoom int) {
	t.Helper()

	line := pixelLine([2]float64{500.25, 140.5}, [2]float64{524.75, 163.25})
	left, right, reference := heatmap.NewRaster(zoom), heatmap.NewRaster(zoom), heatmap.NewRaster(zoom)
	left.Add(line, [4]float64{0, 0, 512, 512})
	right.Add(line, [4]float64{512, 0, 1024, 512})
	reference.Add(line, [4]float64{256, 0, 768, 512})
	leftImage, rightImage, referenceImage := rasterImage(t, left, 100), rasterImage(t, right, 100), rasterImage(t, reference, 100)

	for x := 509; x < 515; x++ {
		for y := 140; y < 166; y++ {
			got := leftImage.At(x, y)
			if x >= heatmap.TileSize {
				got = rightImage.At(x-heatmap.TileSize, y)
			}

			require.Equal(t, referenceImage.At(x-256, y), got, "zoom %d, global pixel (%d, %d)", zoom, x, y)
		}
	}
}

func TestNearbyRoutesRetainAWhiteGapAtEveryDensity(t *testing.T) {
	t.Parallel()

	for _, count := range []int{1, 25} {
		raster := heatmap.NewRaster(18)

		lines := append(
			pixelLine([2]float64{10, 12.25}, [2]float64{20, 12.25}),
			pixelLine([2]float64{10, 15.75}, [2]float64{20, 15.75})...,
		)

		for range count {
			raster.Add(lines, [4]float64{0, 0, 512, 512})
		}

		output := rasterImage(t, raster, 100)
		require.Equal(t, output.At(15, 12), output.At(15, 16), "both route cores retain the same density")
		require.Equal(t, color.NRGBA{R: 255, G: 255, B: 255, A: 220}, output.At(15, 14), "nearby routes remain distinct")
	}
}
