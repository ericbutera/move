package heatmap_test

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"

	"github.com/ericbutera/move/internal/heatmap"
	"github.com/stretchr/testify/require"
)

func TestCoverageCountsEachActivityOnceEvenWhenItRepeatsThePath(t *testing.T) {
	t.Parallel()

	raster := heatmap.NewRaster()
	line := [][]float64{{10, 500}, {20, 500}}
	raster.Add([][][]float64{line, line}, [4]float64{0, 0, 512, 512})
	data, err := raster.PNG()
	require.NoError(t, err)
	output, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 100}, output.At(15, 12))
	raster.Add([][][]float64{line}, [4]float64{0, 0, 512, 512})
	data, err = raster.PNG()
	require.NoError(t, err)
	output, err = png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223, A: 155}, output.At(15, 12))
	require.Equal(t, color.NRGBA{R: 0, G: 96, B: 223}, output.At(15, 13), "coverage does not paint a halo")
}

func TestNeighboringTileBoundsMeetExactly(t *testing.T) {
	t.Parallel()

	left, right := heatmap.TileBounds(14, 8191, 8192), heatmap.TileBounds(14, 8192, 8192)
	require.InDelta(t, left[2], right[0], 1e-8)
	require.InDelta(t, left[1], right[1], 1e-8)
}
