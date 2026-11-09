package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/stretchr/testify/require"
)

func TestSegmentProgressRequestNormalizesAndValidatesEveryRange(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"", "all", "year", "six_months", "month", "week", "day"} {
		request, err := (models.SegmentProgressRequest{Range: mode, Date: "2026-11-08"}).Prepare()
		require.NoError(t, err)
		require.Equal(t, 1, request.Page)
		require.NotEmpty(t, request.Window().Grain)
	}

	for _, request := range []models.SegmentProgressRequest{
		{Page: -1}, {Page: 10001}, {Range: "invalid"}, {Date: "2026-02-30"},
	} {
		_, err := request.Prepare()
		require.Error(t, err)
	}
}
