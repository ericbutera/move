//go:build integration

package activities_test

import (
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// A native fixture follows the actual stages, saved decisions and API readers.
// This closes the former geometric-fixture shortcut around production normalization.
func TestNativeRidePublishesSavedViewsAndMatchesSegmentsInEitherImportOrder(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	objects := objectstorage.Objects(t)
	source, _ := nativeRideSource(t, objects, owner, "City Climbing 5k.fit")
	summaries, recorded, definitions := activities.NewRepository(client), recordings.New(client), segments.New(client)
	steps := &ingestion.Activities{Objects: objects, Recordings: recorded, Summaries: summaries, Segments: definitions}
	reference := publishNativeRide(t, steps, source)
	require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
	request := models.AnalysisRequest{ID: reference.ID, EffortPage: 1, LapPage: 1}
	service := services.NewActivities(summaries)
	before, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, "ready", before.Status.Signals)
	require.Equal(t, "empty", before.Status.Segments)
	require.NotEmpty(t, before.ChartPoints)
	require.LessOrEqual(t, len(before.ChartPoints), recording.MaxChartPoints)
	require.Empty(t, before.SegmentEfforts)
	require.Positive(t, before.LapCount)
	require.NotNil(t, before.Laps[0].DurationSeconds)
	saved, err := service.Get(t.Context(), owner, reference.ID)
	require.NoError(t, err)
	require.NotNil(t, saved.Metrics.Distance)
	require.True(t, saved.HasRoute)
	route, err := service.Route(t.Context(), owner, reference.ID)
	require.NoError(t, err)
	require.NotEmpty(t, route.Parts)
	for _, source := range fixtures.Files(t, "segments") {
		definition, err := segment.Decode(t.Context(), filepath.Base(source.File), fixtures.Read(t, source))
		require.NoError(t, err)
		definition.SHA256, definition.SourceURI = source.SHA256, "file:///segment/"+source.File
		_, err = definitions.Create(t.Context(), owner, definition)
		require.NoError(t, err)
	}
	pending, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, "pending", pending.Status.Segments)
	// A segment uploaded after its ride rebuilds the current saved history.
	page, err := steps.ListSegmentActivities(t.Context(), owner, uuid.Nil)
	require.NoError(t, err)
	require.Equal(t, []activity.Reference{reference}, page)
	require.NoError(t, steps.MatchActivitySegments(t.Context(), page[0]))
	analysis, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(analysis.SegmentEfforts), 2)
	require.Equal(t, "ready", analysis.Status.Segments)
	assertNativeComparison(t, client, reference, analysis.SegmentEfforts[0])
	require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
	again, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, analysis, again, "retries must preserve stable effort IDs and windows")
	_, err = summaries.Update(t.Context(), owner, models.UpdateActivityRequest{ID: reference.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRun))}})
	require.NoError(t, err)
	require.NoError(t, definitions.MatchActivity(t.Context(), reference))
	running, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Empty(t, running.SegmentEfforts, "a non-cycling classification cannot retain cycling efforts")
	require.Equal(t, "empty", running.Status.Segments)
	require.NoError(t, definitions.Delete(t.Context(), owner, analysis.SegmentEfforts[0].SegmentID))
	require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
	afterDelete, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	for _, effort := range afterDelete.SegmentEfforts {
		require.NotEqual(t, analysis.SegmentEfforts[0].SegmentID, effort.SegmentID)
	}
	request.RecordingID = uuid.NewString()
	_, err = service.Analysis(t.Context(), owner, request)
	require.Error(t, err)
	request.RecordingID = ""
	_, err = service.Analysis(t.Context(), teststorage.User(t, client), request)
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.NoError(t, summaries.Delete(t.Context(), owner, reference.ID))
	require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
	_, err = service.Analysis(t.Context(), owner, request)
	require.ErrorIs(t, err, activity.ErrNotFound)
}
