//go:build integration

package tenancy_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent/segmenteffort"
	"github.com/ericbutera/move/internal/storage/ent/segmentglobaleffort"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSegmentCandidatesSkipRemoteCompletedZerosButKeepMissingAndPriorMatches(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := segments.New(fixture.client)
	definition := candidateDefinition(t, fixture)
	// More than one page of distant activities must not hide the nearby riders.
	remote := make([]activity.Reference, 0, 27)
	for sequence := 2; sequence <= 28; sequence++ {
		reference := saveTenantActivity(t, fixture.client, fixture.left.reference.UserID, sequence).reference
		_, err := fixture.client.ExecContext(t.Context(), "UPDATE route_parts SET route=ST_Translate(route,10,10) WHERE recording_id=$1", reference.RecordingID)
		require.NoError(t, err)
		remote = append(remote, reference)
	}
	before := candidateHistory(t, repository, definition.ID)
	require.Len(t, before, 29, "missing facts must receive explicit zero completions")
	require.ElementsMatch(t, append(remote, fixture.left.reference, fixture.right.reference), before)
	// Remove samples to prove a distant zero result never hydrates/decodes a recording.
	for _, reference := range remote {
		_, err := fixture.client.ExecContext(t.Context(), "DELETE FROM activity_samples WHERE recording_id=$1", reference.RecordingID)
		require.NoError(t, err)
		require.NoError(t, repository.MatchDefinition(t.Context(), reference, definition.ID))
	}
	page, err := repository.MatchingActivityPage(t.Context(), definition.ID, uuid.Nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []activity.Reference{fixture.left.reference, fixture.right.reference}, page)
	_, err = fixture.client.ExecContext(t.Context(), "UPDATE segment_match_results SET effort_count=1 WHERE recording_id=$1 AND segment_id=$2", remote[0].RecordingID, definition.ID)
	require.NoError(t, err)
	page, err = repository.MatchingActivityPage(t.Context(), definition.ID, uuid.Nil)
	require.NoError(t, err)
	require.Len(t, page, 3, "previous positives must be reprocessed even when remote")
	require.NoError(t, repository.MatchDefinition(t.Context(), remote[0], definition.ID))
	page, err = repository.MatchingActivityPage(t.Context(), definition.ID, uuid.Nil)
	require.NoError(t, err)
	require.Len(t, page, 2)
	// Retain and clear an independently published global positive as well.
	stale := remote[1]
	require.NoError(t, fixture.client.SegmentGlobalEffort.Create().SetID(uuid.New()).SetSegmentID(definition.ID).
		SetRecordingID(stale.RecordingID).SetActivityID(stale.ID).SetUserPid(stale.UserID).
		SetStartedAt(time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)).SetStartedAtNs(0).SetDurationSeconds(30).Exec(t.Context()))

	page, err = repository.MatchingActivityPage(t.Context(), definition.ID, uuid.Nil)
	require.NoError(t, err)
	require.Len(t, page, 3)
	require.NoError(t, repository.MatchDefinition(t.Context(), stale, definition.ID))

	require.NoError(t, activities.NewRepository(fixture.client).CreateMatchingSummaries(t.Context(), remote[:25]))
	for _, reference := range []activity.Reference{fixture.left.reference, fixture.right.reference} {
		require.NoError(t, repository.MatchDefinition(t.Context(), reference, definition.ID))
		require.NoError(t, segmentviews.New(fixture.client).CreateEffortViews(t.Context(), reference, definition.ID))

		count, err := fixture.client.SegmentEffort.Query().Where(segmenteffort.SegmentIDEQ(definition.ID), segmenteffort.RecordingIDEQ(reference.RecordingID)).Count(t.Context())
		require.NoError(t, err)
		require.Equal(t, 1, count)
	}
	count, err := fixture.client.SegmentGlobalEffort.Query().Where(segmentglobaleffort.SegmentIDEQ(definition.ID)).Count(t.Context())
	require.NoError(t, err)
	require.Equal(t, 2, count)
}

func candidateHistory(t *testing.T, repository *segments.Repository, id uuid.UUID) []activity.Reference {
	t.Helper()
	references := []activity.Reference{}
	after := uuid.Nil
	for {
		page, err := repository.MatchingActivityPage(t.Context(), id, after)
		require.NoError(t, err)
		references = append(references, page...)
		if len(page) < 25 {
			return references
		}
		after = page[len(page)-1].ID
	}
}

func candidateDefinition(t *testing.T, fixture tenantPair) segment.SavedSegment {
	t.Helper()
	definition, err := segment.Decode(t.Context(), "shared.gpx", []byte(
		"<gpx version=\"1.1\" creator=\"fixture\" xmlns=\"http://www.topografix.com/GPX/1/1\"><trk><trkseg><trkpt lat=\"40\" lon=\"0\"/><trkpt lat=\"40\" lon=\"0.0012\"/></trkseg></trk></gpx>"))
	require.NoError(t, err)
	definition.SHA256, definition.SourceURI = fixture.left.source.SHA256, "file:///shared.gpx"
	saved, err := segments.New(fixture.client).Create(t.Context(), fixture.left.reference.UserID, definition)
	require.NoError(t, err)
	return saved
}
