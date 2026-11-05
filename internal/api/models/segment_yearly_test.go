package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/stretchr/testify/require"
)

func TestSegmentYearlyPageDefaultsAndBounds(t *testing.T) {
	t.Parallel()

	request, err := (models.SegmentYearlyRequest{}).Prepare()
	require.NoError(t, err)
	require.Equal(t, 1, request.Page)

	for _, page := range []int{-1, 10001} {
		_, err := (models.SegmentYearlyRequest{Page: page}).Prepare()
		require.Error(t, err)
	}
}
