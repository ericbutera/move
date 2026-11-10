//go:build integration

package tenancy_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRegenerationPageBulkCompletesDistantRidesAndIsSafeToRetry(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := segments.New(fixture.client)
	definition := candidateDefinition(t, fixture).Reference(fixture.left.reference.UserID)
	definition.Rematch = true
	references := []activity.Reference{fixture.left.reference, fixture.right.reference}
	for _, reference := range references {
		_, err := fixture.client.ExecContext(t.Context(), "UPDATE route_parts SET route=ST_Translate(route,10,10) WHERE recording_id=$1", reference.RecordingID)
		require.NoError(t, err)
		_, err = fixture.client.ExecContext(t.Context(), "DELETE FROM activity_samples WHERE recording_id=$1", reference.RecordingID)
		require.NoError(t, err)
	}
	page := segment.RegenerationPage{Definition: definition, Activities: references}
	for range 2 {
		views, err := repository.MatchRegenerationPage(t.Context(), page)
		require.NoError(t, err)
		require.Empty(t, views, "far completions must not require full effort-view stages")
	}
	count, efforts := regenerationCompletionCounts(t, fixture.client, definition.ID, uuid.Nil)
	require.Equal(t, 2, count)
	require.Zero(t, efforts)
	candidates, err := repository.MatchingActivityPage(t.Context(), definition.ID, uuid.Nil)
	require.NoError(t, err)
	require.Empty(t, candidates, "private and global zero markers must both be complete")
	riders, err := repository.RegenerationRiders(t.Context(), []uuid.UUID{definition.ID}, uuid.Nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []uuid.UUID{fixture.left.reference.UserID, fixture.right.reference.UserID}, riders)
	// Ordinary imports can have global facts for another rider's definition
	// before its private facts are built. Include that rider in final publication.
	_, err = fixture.client.ExecContext(t.Context(), "DELETE FROM segment_match_results WHERE recording_id=$1 AND segment_id=$2", fixture.right.reference.RecordingID, definition.ID)
	require.NoError(t, err)
	riders, err = repository.RegenerationRiders(t.Context(), []uuid.UUID{definition.ID}, uuid.Nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []uuid.UUID{fixture.left.reference.UserID, fixture.right.reference.UserID}, riders)
}

func TestRegenerationPageRetainsNearbyMatchesAndClearsPriorRemotePositives(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := segments.New(fixture.client)
	definition := candidateDefinition(t, fixture).Reference(fixture.left.reference.UserID)
	definition.Rematch = true
	page := segment.RegenerationPage{Definition: definition, Activities: []activity.Reference{fixture.left.reference, fixture.right.reference}}
	views, err := repository.MatchRegenerationPage(t.Context(), page)
	require.NoError(t, err)
	require.ElementsMatch(t, page.Activities, views)
	// A previous positive must use the ordinary replacement producer, not the
	// insert-only fast path, so both private and global efforts disappear.
	_, err = fixture.client.ExecContext(t.Context(), "UPDATE route_parts SET route=ST_Translate(route,10,10) WHERE recording_id=$1", fixture.right.reference.RecordingID)
	require.NoError(t, err)
	views, err = repository.MatchRegenerationPage(t.Context(), page)
	require.NoError(t, err)
	require.Equal(t, []activity.Reference{fixture.left.reference}, views)
	_, efforts := regenerationCompletionCounts(t, fixture.client, definition.ID, fixture.right.reference.RecordingID)
	require.Zero(t, efforts)
	count, err := fixture.client.SegmentGlobalEffort.Query().Count(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestRegenerationPageSkipsChangedDeletedAndForeignRecordingSelections(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := segments.New(fixture.client)
	definition := candidateDefinition(t, fixture).Reference(fixture.left.reference.UserID)
	definition.Rematch = true
	foreign := fixture.left.reference
	foreign.UserID = fixture.right.reference.UserID
	stale := fixture.right.reference
	stale.SHA256 = "outdated"
	views, err := repository.MatchRegenerationPage(t.Context(), segment.RegenerationPage{Definition: definition, Activities: []activity.Reference{foreign, stale}})
	require.NoError(t, err)
	require.Empty(t, views)
	require.NoError(t, fixture.client.Activity.UpdateOneID(fixture.left.reference.ID).SetDeletedAt(definition.CreatedAt).Exec(t.Context()))
	views, err = repository.MatchRegenerationPage(t.Context(), segment.RegenerationPage{Definition: definition, Activities: []activity.Reference{fixture.left.reference}})
	require.NoError(t, err)
	require.Empty(t, views)
	count, _ := regenerationCompletionCounts(t, fixture.client, definition.ID, uuid.Nil)
	require.Zero(t, count)
	require.NoError(t, fixture.client.Activity.Update().Where(activityrow.IDEQ(fixture.right.reference.ID)).SetRecordingSha256(strings.Repeat("f", 64)).Exec(t.Context()))
	views, err = repository.MatchRegenerationPage(t.Context(), segment.RegenerationPage{Definition: definition, Activities: []activity.Reference{fixture.right.reference}})
	require.NoError(t, err)
	require.Empty(t, views)
}

func TestRegenerationPageRejectsChangedDefinitionBeforeWriting(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := segments.New(fixture.client)
	definition := candidateDefinition(t, fixture).Reference(fixture.left.reference.UserID)
	definition.Rematch = true
	definition.SHA256 = "outdated"
	_, err := repository.MatchRegenerationPage(t.Context(), segment.RegenerationPage{Definition: definition, Activities: []activity.Reference{fixture.left.reference}})
	require.ErrorIs(t, err, segment.ErrNotFound)
	count, _ := regenerationCompletionCounts(t, fixture.client, definition.ID, uuid.Nil)
	require.Zero(t, count)
}

func regenerationCompletionCounts(t *testing.T, client *ent.Client, id, recording uuid.UUID) (int, int) {
	t.Helper()
	rows, err := client.QueryContext(t.Context(), `SELECT COUNT(*),COALESCE(SUM(effort_count),0) FROM segment_match_results
 WHERE segment_id=$1 AND ($2='00000000-0000-0000-0000-000000000000'::uuid OR recording_id=$2)`, id, recording)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var count, efforts int
	require.NoError(t, rows.Scan(&count, &efforts))
	require.False(t, rows.Next())
	require.NoError(t, rows.Err())
	return count, efforts
}
