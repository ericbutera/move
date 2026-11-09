//go:build integration

package segmentviews_test

import (
	"os"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/migration"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestSharedSegmentPublishesIndependentPersonalResultsForAllRiders(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"activity import", "segment history"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			fixture := newSegmentHistory(t)
			first := fixture.record(t, 1, 40, "a")
			id := fixture.segment(t, "d", first)
			views := segmentviews.New(fixture.client)
			require.NoError(t, views.CreateSplitBests(t.Context(), fixture.owner, id))

			before := readSharedPersonalResults(t, fixture, fixture.owner, id)
			rider := teststorage.User(t, fixture.client)
			reference := publish(t, fixture.client, rider, 2, 20, "b")
			matches := segments.New(fixture.client)
			if mode == "activity import" {
				require.NoError(t, matches.MatchActivity(t.Context(), reference))
			} else {
				require.NoError(t, matches.EnsureDefinition(t.Context(), reference, id))
				require.NoError(t, matches.EnsureDefinition(t.Context(), reference, id))
				require.NoError(t, matches.MatchDefinition(t.Context(), reference, id))
			}

			require.NoError(t, views.CreateEffortViews(t.Context(), reference, id))
			require.NoError(t, views.CreateStandings(t.Context(), rider, id))
			require.NoError(t, views.CreateSplitBests(t.Context(), rider, id))
			require.NoError(t, views.CreateAchievements(t.Context(), rider, id))
			after := readSharedPersonalResults(t, fixture, rider, id)

			require.Len(t, after.progress.Points, 1)
			require.Equal(t, reference.ID, after.progress.Points[0].ActivityID)
			require.Equal(t, 20.0, after.progress.Points[0].DurationSeconds)
			require.Equal(t, 1, after.splits.EffortCount)
			require.Equal(t, before, readSharedPersonalResults(t, fixture, fixture.owner, id))
			_, err := views.Comparison(t.Context(), fixture.owner, models.SegmentComparisonRequest{
				ID: id, Efforts: after.progress.Points[0].EffortID.String(),
			})
			require.Error(t, err)

			shared, err := matches.Get(t.Context(), rider, id)
			require.NoError(t, err)
			require.False(t, *shared.CanManage)
			require.Equal(t, 1, shared.Statistics.EffortCount)
		})
	}
}

type sharedPersonalResults struct {
	progress models.SegmentProgressPage
	splits   models.SegmentSplits
}

func readSharedPersonalResults(t *testing.T, fixture segmentHistory, owner, id uuid.UUID) sharedPersonalResults {
	t.Helper()

	views := segmentviews.New(fixture.client)
	request, err := (models.SegmentProgressRequest{ID: id, Range: "all"}).Prepare()
	require.NoError(t, err)
	progress, err := views.Progress(t.Context(), owner, request)
	require.NoError(t, err)
	splits, err := views.Splits(t.Context(), owner, models.SegmentSplitsRequest{ID: id, Count: 5})
	require.NoError(t, err)

	return sharedPersonalResults{progress: progress, splits: splits}
}

func TestSharedSegmentMigrationPreservesPopulatedPersonalPublications(t *testing.T) {
	t.Parallel()

	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 40, "a")
	id := fixture.segment(t, "d", first)
	require.NoError(t, segmentviews.New(fixture.client).CreateSplitBests(t.Context(), fixture.owner, id))
	before := readSharedPersonalResults(t, fixture, fixture.owner, id)
	provider, err := goose.NewProvider(goose.DialectPostgres, fixture.connection.SQLDB,
		os.DirFS("../../../internal/migration/migrations"))
	require.NoError(t, err)
	_, err = provider.Down(t.Context())
	require.NoError(t, err)
	require.NoError(t, migration.Apply(t.Context(), fixture.connection.SQLDB))
	require.Equal(t, before, readSharedPersonalResults(t, fixture, fixture.owner, id))
}
