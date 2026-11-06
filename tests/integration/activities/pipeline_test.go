//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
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
	steps := &ingestion.Activities{Objects: objects, Recordings: recorded, Summaries: summaries, Readiness: summaries, Segments: definitions, Climbs: summaries, SegmentViews: segmentviews.New(client)}
	reference := publishNativeRide(t, steps, source)
	requireNativeZones(t, client, reference)
	require.NoError(t, steps.CreateClimbs(t.Context(), reference))
	require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
	request := models.AnalysisRequest{SessionPage: 1, ID: reference.ID, EffortPage: 1, LapPage: 1}
	service := services.NewActivities(summaries)
	before, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, "ready", before.Status.Signals)
	require.Equal(t, "ready", before.Status.Climbs)
	require.Positive(t, before.ClimbCount)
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
	definitionFiles := saveNativeSegmentDefinitions(t, definitions, owner)
	pending, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, "pending", pending.Status.Segments)
	// A segment uploaded after its ride rebuilds the current saved history.
	page, err := steps.ListSegmentActivities(t.Context(), owner, uuid.Nil)
	require.NoError(t, err)
	require.Equal(t, []activity.Reference{reference}, page)
	require.NoError(t, steps.MatchActivitySegments(t.Context(), page[0]))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{page[0]}))
	require.NoError(t, steps.CreateActivityEffortViews(t.Context(), page[0]))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{page[0]}))
	analysis, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	assertNativeSegmentWindows(t, definitionFiles, analysis)
	require.Equal(t, "ready", analysis.Status.Segments)
	assertNativeAwards(t, client, reference, analysis)
	analysis, err = service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, "ready", analysis.Status.EffortViews)
	for _, effort := range analysis.SegmentEfforts {
		assertNativeComparison(t, client, reference, effort)
	}
	assertNativeMap(t, client, reference, analysis)
	require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
	require.NoError(t, steps.CreateActivityEffortViews(t.Context(), reference))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
	assertNativeAwards(t, client, reference, analysis)
	again, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, analysis, again, "retries must preserve stable effort IDs and windows")
	_, err = summaries.Update(t.Context(), owner, models.UpdateActivityRequest{ID: reference.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRun))}})
	require.NoError(t, err)
	require.NoError(t, definitions.MatchActivity(t.Context(), reference))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
	running, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Empty(t, running.SegmentEfforts, "a non-cycling classification cannot retain cycling efforts")
	require.Equal(t, "empty", running.Status.Segments)
	retainedDefinition, err := definitions.Get(t.Context(), owner, analysis.SegmentEfforts[0].SegmentID)
	require.NoError(t, err)
	require.ErrorIs(t, definitions.Delete(t.Context(), retainedDefinition.Reference(owner)), segment.ErrImmutable)
	currentDefinition, err := definitions.Get(t.Context(), owner, retainedDefinition.ID)
	require.NoError(t, err)
	require.Equal(t, retainedDefinition, currentDefinition)
	require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
	afterDelete, err := service.Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Empty(t, afterDelete.SegmentEfforts)
	request.RecordingID = uuid.NewString()
	_, err = service.Analysis(t.Context(), owner, request)
	require.Error(t, err)
	request.RecordingID = ""
	_, err = service.Analysis(t.Context(), teststorage.User(t, client), request)
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.NoError(t, summaries.Delete(t.Context(), owner, reference.ID))
	require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
	_, err = service.Analysis(t.Context(), owner, request)
	require.ErrorIs(t, err, activity.ErrNotFound)
}
