package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/stretchr/testify/require"
)

func TestSplitRequestDefaultsAndSupportedCounts(t *testing.T) {
	t.Parallel()

	request, err := (models.SegmentSplitsRequest{}).Prepare()
	require.NoError(t, err)
	require.Equal(t, 10, request.Count)

	for _, count := range []int{5, 10, 20} {
		_, err := (models.SegmentSplitsRequest{Count: count}).Prepare()
		require.NoError(t, err)
	}

	for _, count := range []int{-1, 1, 11, 100} {
		_, err := (models.SegmentSplitsRequest{Count: count}).Prepare()
		require.Error(t, err)
	}
}
