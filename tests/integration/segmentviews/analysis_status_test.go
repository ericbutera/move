//go:build integration

package segmentviews_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMatchingCompletionDoesNotCompleteChartsOrEffortPlayback(t *testing.T) {
	t.Parallel()
	fixture := newAnalysisFixture(t)
	fixture.requireStatus(t, "pending", "pending", "pending")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), fixture.reference, fixture.segmentID))
	fixture.publishReadiness(t)
	fixture.requireStatus(t, "pending", "ready", "pending")
	require.NoError(t, segmentviews.New(fixture.client).CreateEffortViews(t.Context(), fixture.reference, fixture.segmentID))
	fixture.publishReadiness(t)
	fixture.requireStatus(t, "pending", "ready", "ready")
	fixture.saveViews(t)
	fixture.requireStatus(t, "ready", "ready", "ready")
}

func TestAnalysisFailuresStayIndependentAndCompletedRetriesWin(t *testing.T) {
	t.Parallel()
	fixture := newAnalysisFixture(t)
	repository := activities.NewRepository(fixture.client)
	require.NoError(t, repository.RecordViewFailure(t.Context(), fixture.reference, "Signal failure"))
	require.NoError(t, repository.RecordMatchingFailure(t.Context(), fixture.reference, "Matching failure"))
	fixture.requireStatus(t, "failed", "failed", "failed")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), fixture.reference, fixture.segmentID))
	fixture.publishReadiness(t)
	fixture.requireStatus(t, "failed", "ready", "failed")
	fixture.saveViews(t)
	fixture.requireStatus(t, "ready", "ready", "failed")
	require.NoError(t, segmentviews.New(fixture.client).CreateEffortViews(t.Context(), fixture.reference, fixture.segmentID))
	fixture.publishReadiness(t)
	fixture.requireStatus(t, "ready", "ready", "ready")
}

func TestAnalysisRejectsAnInconsistentSelectedChecksum(t *testing.T) {
	t.Parallel()
	fixture := newAnalysisFixture(t)
	require.NoError(t, fixture.client.Activity.UpdateOneID(fixture.reference.ID).SetRecordingSha256(strings.Repeat("f", 64)).Exec(t.Context()))
	_, err := activities.NewRepository(fixture.client).Analysis(t.Context(), fixture.reference.UserID,
		models.AnalysisRequest{SessionPage: 1, ID: fixture.reference.ID, EffortPage: 1, LapPage: 1}, fixture.reference.RecordingID)
	require.ErrorIs(t, err, activity.ErrNotFound)
}

type analysisFixture struct {
	client    *ent.Client
	reference activity.Reference
	segmentID uuid.UUID
}

func newAnalysisFixture(t *testing.T) analysisFixture {
	t.Helper()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	definition := createDefinition(t, client, owner)
	return analysisFixture{client: client, reference: publish(t, client, owner, 1, 30, "a"), segmentID: definition.ID}
}

func (fixture analysisFixture) saveViews(t *testing.T) {
	t.Helper()
	source, err := activities.NewRepository(fixture.client).ReplacementSource(t.Context(), fixture.reference.UserID, fixture.reference.ID)
	require.NoError(t, err)
	require.NoError(t, recordings.New(fixture.client).SaveViews(t.Context(), source.Source, fixture.reference.RecordingID.String()))
}

func (fixture analysisFixture) requireStatus(t *testing.T, signals, matches, playback string) {
	t.Helper()
	result, err := activities.NewRepository(fixture.client).Analysis(t.Context(), fixture.reference.UserID,
		models.AnalysisRequest{SessionPage: 1, ID: fixture.reference.ID, EffortPage: 1, LapPage: 1}, fixture.reference.RecordingID)
	require.NoError(t, err)
	require.Equal(t, fixture.reference.SHA256, result.RecordingSHA256)
	require.Equal(t, models.AnalysisStatus{
		Signals: signals, Segments: matches, EffortViews: playback,
		Laps: "empty", Climbs: "pending", HeartRateZones: "pending",
	}, result.Status)
	for _, effort := range result.SegmentEfforts {
		require.Equal(t, playback, effort.PlaybackStatus)
	}
}
