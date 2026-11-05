//go:build integration

package segmentviews_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMatchingReadinessUsesSavedFactsWithoutMatchingOrPointScans(t *testing.T) {
	t.Parallel()
	_, fixture := newCountFixture(t)
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(),
		"LOCK TABLE segment_match_results,segment_effort_points,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	result := readCountsAnalysis(t, fixture, 1)
	require.Equal(t, 1, result.SegmentEffortCount)
	require.Equal(t, "ready", result.Status.Segments)
	require.Equal(t, "ready", result.Status.EffortViews)
}

func TestNewDefinitionInvalidatesOnlyItsOwnersSavedReadiness(t *testing.T) {
	t.Parallel()
	_, fixture := newCountFixture(t)
	other := teststorage.User(t, fixture.client)
	otherReference := publish(t, fixture.client, other, 1, 30, "b")
	publishMatchingSummary(t, fixture.client, otherReference)
	createDefinitionWithHash(t, fixture.client, other, "e")
	requireSavedMatchingCount(t, fixture.client, fixture.reference, 1)
	publishMatchingSummary(t, fixture.client, otherReference)
	createDefinition(t, fixture.client, fixture.reference.UserID) // same source is a no-op
	requireSavedMatchingCount(t, fixture.client, fixture.reference, 1)
	created := createDefinitionWithHash(t, fixture.client, fixture.reference.UserID, "f")
	requireSavedMatchingCount(t, fixture.client, fixture.reference, 0)
	requireSavedMatchingCount(t, fixture.client, otherReference, 1)
	pending := readCountsAnalysis(t, fixture, 1)
	require.Equal(t, "pending", pending.Status.Segments)
	require.Equal(t, "pending", pending.Status.EffortViews)
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), fixture.reference, created.ID))
	fixture.publishReadiness(t)
	result := readCountsAnalysis(t, fixture, 1)
	require.Equal(t, 2, result.SegmentEffortCount)
	require.Equal(t, "ready", result.Status.Segments)
	require.Equal(t, "pending", result.Status.EffortViews)
}

func TestDefinitionDeletionRepublishesRemainingReadinessWithoutRematching(t *testing.T) {
	t.Parallel()
	_, fixture := newCountFixture(t)
	repository := segments.New(fixture.client)
	definition, err := repository.Get(t.Context(), fixture.reference.UserID, fixture.segmentID)
	require.NoError(t, err)
	require.NoError(t, repository.Delete(t.Context(), definition.Reference(fixture.reference.UserID)))
	requireSavedMatchingCount(t, fixture.client, fixture.reference, 0)
	fixture.publishReadiness(t)
	result := readCountsAnalysis(t, fixture, 1)
	require.Zero(t, result.SegmentEffortCount)
	require.Empty(t, result.SegmentEfforts)
	require.Equal(t, "empty", result.Status.Segments)
	require.Equal(t, "empty", result.Status.EffortViews)
	require.NoError(t, repository.Delete(t.Context(), definition.Reference(fixture.reference.UserID)))
	requireSavedMatchingCount(t, fixture.client, fixture.reference, 1)
}

func TestMatchingSummarySkipsStaleSourcesAndClearsOnlyItsOwnOutputs(t *testing.T) {
	t.Parallel()
	_, fixture := newCountFixture(t)
	other := publish(t, fixture.client, fixture.reference.UserID, 2, 30, "b")
	publishMatchingSummary(t, fixture.client, other)
	before := readCountsAnalysis(t, fixture, 1)
	wrongOwner, wrongHash := fixture.reference, fixture.reference
	wrongOwner.UserID, wrongHash.SHA256 = uuid.New(), strings.Repeat("f", 64)
	publishMatchingSummary(t, fixture.client, wrongOwner)
	publishMatchingSummary(t, fixture.client, wrongHash)
	require.Equal(t, before, readCountsAnalysis(t, fixture, 1))
	mutateSource(t, fixture.client, fixture.reference, "replace")
	publishMatchingSummary(t, fixture.client, fixture.reference)
	requireSavedMatchingCount(t, fixture.client, fixture.reference, 0)
	requireSavedMatchingCount(t, fixture.client, other, 1)
}

func TestAnalysisSummaryAndEffortsShareASnapshotDuringDefinitionDeletion(t *testing.T) {
	t.Parallel()
	connection, fixture := newCountFixture(t)
	repository := segments.New(fixture.client)
	definition, err := repository.Get(t.Context(), fixture.reference.UserID, fixture.segmentID)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	measured, called := teststorage.DuringQuery(connection, "SELECT e.id,e.segment_id,s.title", func() {
		require.NoError(t, repository.Delete(ctx, definition.Reference(fixture.reference.UserID)))
	})
	result, err := activities.NewRepository(measured).Analysis(ctx, fixture.reference.UserID,
		models.AnalysisRequest{SessionPage: 1, ID: fixture.reference.ID, EffortPage: 1, LapPage: 1}, fixture.reference.RecordingID)
	require.NoError(t, err)
	require.True(t, *called)
	require.Equal(t, 1, result.SegmentEffortCount)
	require.Len(t, result.SegmentEfforts, 1)
	require.Equal(t, "ready", result.Status.Segments)
	fixture.publishReadiness(t)
	require.Equal(t, "empty", readCountsAnalysis(t, fixture, 1).Status.Segments)
}
