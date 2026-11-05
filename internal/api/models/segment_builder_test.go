package models_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func cropRequest() models.CreateSegmentFromActivityRequest {
	return models.CreateSegmentFromActivityRequest{ID: uuid.New(), Body: models.SegmentCrop{Title: " Hill ", RecordingID: uuid.New(), SHA256: strings.Repeat("a", 64), FirstSample: 2, LastSample: 9}}
}

func TestSegmentCropPreparesTheNameAndRetainsSourceBounds(t *testing.T) {
	t.Parallel()

	request := cropRequest()
	prepared, err := request.Prepare()
	require.NoError(t, err)
	require.Equal(t, "Hill", prepared.Body.Title)
	require.Equal(t, request.ID, prepared.Source().ActivityID)
	require.Equal(t, 2, prepared.Source().FirstSample)
}

func TestSegmentCropRejectsMissingSourceOrReversedWindow(t *testing.T) {
	t.Parallel()

	for _, change := range []func(*models.SegmentCrop){func(value *models.SegmentCrop) { value.SHA256 = "invalid" }, func(value *models.SegmentCrop) { value.LastSample = value.FirstSample }, func(value *models.SegmentCrop) { value.PartNo = -1 }} {
		request := cropRequest()
		change(&request.Body)
		_, err := request.Prepare()
		require.ErrorIs(t, err, segment.ErrInvalid)
	}
}
