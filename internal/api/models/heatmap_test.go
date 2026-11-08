package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/heatmap"
	"github.com/stretchr/testify/require"
)

func TestHeatmapTilePaletteValidation(t *testing.T) {
	t.Parallel()

	for _, palette := range []heatmap.Palette{"", heatmap.PaletteBlue, heatmap.PaletteRedHeat} {
		require.NoError(t, (models.HeatmapTileRequest{Palette: palette}).Validate())
	}

	require.Error(t, (models.HeatmapTileRequest{Palette: "invented"}).Validate())
}
