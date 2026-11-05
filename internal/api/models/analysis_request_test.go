package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/stretchr/testify/require"
)

func TestAnalysisPagesDefaultIndependentlyAndRejectInvalidOffsets(t *testing.T) {
	t.Parallel()

	request, err := (models.AnalysisRequest{LapPage: 3}).Prepare()
	require.NoError(t, err)
	require.Equal(t, 1, request.EffortPage)
	require.Equal(t, 1, request.ClimbPage)
	require.Equal(t, 3, request.LapPage)
	require.Equal(t, 1, request.SessionPage)

	for _, input := range []models.AnalysisRequest{
		{SessionPage: -1},
		{SessionPage: 10001},
		{LapPage: -1},
		{EffortPage: 10001},
		{LapPage: 10001},
		{ClimbPage: -1},
		{ClimbPage: 10001},
	} {
		_, err := input.Prepare()
		require.ErrorIs(t, err, pagination.ErrInvalidCursor)
	}
}
