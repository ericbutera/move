//go:build integration

package segments_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestBuilderReadsOnlyTheOwnedContinuousSavedSource(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	_, reference := teststorage.NativeSessions(t, client, fitfixtures.Sessions())
	repository := segments.New(client)
	source, err := repository.Builder(t.Context(), reference.UserID, models.SegmentBuilderRequest{ID: reference.ID, Page: 1})
	require.NoError(t, err)
	require.Equal(t, "ready", source.Status)
	require.GreaterOrEqual(t, len(source.Points), 2)
	request := cropFrom(source)
	points, err := repository.Crop(t.Context(), reference.UserID, request)
	require.NoError(t, err)
	require.Equal(t, source.Points, points)
	_, err = repository.Builder(t.Context(), teststorage.User(t, client), models.SegmentBuilderRequest{ID: reference.ID, Page: 1})
	require.ErrorIs(t, err, activity.ErrNotFound)
	request.Body.SHA256 = strings.Repeat("f", 64)
	_, err = repository.Crop(t.Context(), reference.UserID, request)
	require.ErrorIs(t, err, segment.ErrBuilderChanged)
	request = cropFrom(source)
	request.Body.LastSample = source.Points[len(source.Points)-1].SampleNo + 100
	_, err = repository.Crop(t.Context(), reference.UserID, request)
	require.ErrorIs(t, err, segment.ErrInvalid)
}

func TestBuilderSourcePersistsWithTheImmutableDefinition(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	_, reference := teststorage.NativeSessions(t, client, fitfixtures.Sessions())
	repository := segments.New(client)
	source, err := repository.Builder(t.Context(), reference.UserID, models.SegmentBuilderRequest{ID: reference.ID, Page: 1})
	require.NoError(t, err)
	definition := segmentDefinition(t)
	origin := cropFrom(source).Source()
	definition.Builder = &origin
	saved, err := repository.Create(t.Context(), reference.UserID, definition)
	require.NoError(t, err)
	again, err := repository.Create(t.Context(), reference.UserID, definition)
	require.NoError(t, err)
	require.Equal(t, saved.ID, again.ID)
	rows, err := client.QueryContext(t.Context(), "SELECT recording_sha256,first_sample,last_sample FROM segment_builder_sources WHERE segment_id=$1", saved.ID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var hash string
	var first, last int
	require.NoError(t, rows.Scan(&hash, &first, &last))
	require.Equal(t, origin.SHA256, hash)
	require.Equal(t, origin.FirstSample, first)
	require.Equal(t, origin.LastSample, last)
}

func cropFrom(source models.SegmentBuilder) models.CreateSegmentFromActivityRequest {
	return models.CreateSegmentFromActivityRequest{ID: source.ActivityID, Body: models.SegmentCrop{Title: "Test crop", RecordingID: source.RecordingID, SHA256: source.SHA256, PartNo: source.PartNo, FirstSample: source.Points[0].SampleNo, LastSample: source.Points[len(source.Points)-1].SampleNo}}
}
