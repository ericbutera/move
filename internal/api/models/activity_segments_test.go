package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestActivitySegmentPagesBindToAnOptionalRecording(t *testing.T) {
	t.Parallel()

	request := models.ActivitySegmentsRequest{RecordingID: uuid.NewString()}
	prepared, err := request.Prepare()
	require.NoError(t, err)
	require.Equal(t, 1, prepared.Page)
	require.Equal(t, request.RecordingID, prepared.RecordingID)

	for _, input := range []models.ActivitySegmentsRequest{{Page: -1}, {Page: 10001}, {RecordingID: "broken"}} {
		_, err := input.Prepare()
		require.ErrorIs(t, err, pagination.ErrInvalidCursor)
	}
}
