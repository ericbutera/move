//go:build integration

package activities_test

import (
	"os"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestEmptyMatchResultsCompleteAndDeletionClearsPending(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	recorded, summaries, definitions := recordings.New(client), activities.NewRepository(client), segments.New(client)
	value := recording.New(activity.Import{UserID: owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///no-gps"})
	value.Summary = activity.Summary{Title: "GPS-free ride", Sport: activity.SportRoadRide}
	value.Samples = []activity.Sample{{HeartRate: new(120.0)}}
	id, err := teststorage.PublishRecording(t.Context(), recorded, value)
	require.NoError(t, err)
	saved, reference, err := recorded.Summary(t.Context(), activity.Import(value.Source), id)
	require.NoError(t, err)
	require.NoError(t, summaries.Save(t.Context(), saved, reference))
	data, err := os.ReadFile("../../../internal/segment/testdata/route.gpx")
	require.NoError(t, err)
	definition, err := segment.Decode(t.Context(), "route.gpx", data)
	require.NoError(t, err)
	definition.SHA256, definition.SourceURI = strings.Repeat("b", 64), "file:///route"
	_, err = definitions.Create(t.Context(), other, definition)
	require.NoError(t, err)
	request := models.AnalysisRequest{ID: reference.ID, EffortPage: 1, LapPage: 1}
	before, err := summaries.Analysis(t.Context(), owner, request, reference.RecordingID)
	require.NoError(t, err)
	require.True(t, before.MatchingReady, "another owner's definitions cannot make this ride pending")
	route, err := definitions.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	pending, err := summaries.Analysis(t.Context(), owner, request, reference.RecordingID)
	require.NoError(t, err)
	require.False(t, pending.MatchingReady)
	require.NoError(t, definitions.MatchActivity(t.Context(), reference))
	completed, err := summaries.Analysis(t.Context(), owner, request, reference.RecordingID)
	require.NoError(t, err)
	require.True(t, completed.MatchingReady)
	require.Empty(t, completed.SegmentEfforts)
	require.NoError(t, definitions.MatchActivity(t.Context(), reference))
	again, err := summaries.Analysis(t.Context(), owner, request, reference.RecordingID)
	require.NoError(t, err)
	require.Equal(t, completed, again)
	require.NoError(t, definitions.Delete(t.Context(), owner, route.ID))
	definition.SHA256 = strings.Repeat("c", 64)
	next, err := definitions.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	pending, err = summaries.Analysis(t.Context(), owner, request, reference.RecordingID)
	require.NoError(t, err)
	require.False(t, pending.MatchingReady, "a new definition needs its own result")
	require.NoError(t, definitions.Delete(t.Context(), owner, next.ID))
	afterDelete, err := summaries.Analysis(t.Context(), owner, request, reference.RecordingID)
	require.NoError(t, err)
	require.True(t, afterDelete.MatchingReady, "deleted pending definitions cannot block completion")
}
