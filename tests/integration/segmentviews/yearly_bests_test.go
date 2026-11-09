//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestYearlyPublicationSavesWinnersAndChangesWithStableRetries(t *testing.T) {
	t.Parallel()
	fixture, id, _ := yearlyHistory(t)
	repository := segmentviews.New(fixture.client)
	page := readYears(t, fixture, id)

	require.Equal(t, 3, page.Total)
	require.Equal(t, 2023, page.Years[0].Year)
	require.Equal(t, 20.0, page.Years[0].DurationSeconds)
	require.Equal(t, new(10.0), page.Years[0].ImprovementPreviousSeconds)
	require.Equal(t, 20.0, page.Years[0].ImprovementFirstSeconds)
	require.NoError(t, repository.CreateStandings(t.Context(), fixture.owner, id))
	require.Equal(t, page.Years, readYears(t, fixture, id).Years)
	shared, err := repository.YearlyBests(t.Context(), uuid.New(), models.SegmentYearlyRequest{ID: id, Page: 1})
	require.NoError(t, err)
	require.Empty(t, shared.Years)
	require.Nil(t, shared.CalculatedAt)
}

func TestYearlyWinnerInvalidationAndSavedReads(t *testing.T) {
	t.Parallel()
	fixture, id, references := yearlyHistory(t)
	mutateSource(t, fixture.client, references[2], "delete")
	fixture.refresh(t, id)
	page := readYears(t, fixture, id)
	require.Equal(t, 2, page.Total)
	require.Equal(t, 2021, page.Years[0].Year)

	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE segment_efforts,segment_standings,segment_effort_points,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	saved, err := segmentviews.New(fixture.client).YearlyBests(ctx, fixture.owner, models.SegmentYearlyRequest{ID: id, Page: 1})
	require.NoError(t, err)
	require.Equal(t, page, saved)
}

func TestYearlyPublicationDistinguishesPendingAndEmpty(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	definition := createDefinition(t, fixture.client, fixture.owner)
	require.Nil(t, readYears(t, fixture, definition.ID).CalculatedAt)
	require.NoError(t, segmentviews.New(fixture.client).CreateStandings(t.Context(), fixture.owner, definition.ID))
	saved := readYears(t, fixture, definition.ID)
	require.NotNil(t, saved.CalculatedAt)
	require.Empty(t, saved.Years)
	require.Zero(t, saved.Total)
}

func yearlyHistory(t *testing.T) (segmentHistory, uuid.UUID, []activity.Reference) {
	t.Helper()
	fixture := newSegmentHistory(t)
	references := []activity.Reference{
		fixture.record(t, 1, 40, "a"), fixture.record(t, 2, 30, "b"), fixture.record(t, 3, 20, "c"),
	}
	id := fixture.segment(t, "d", references...)
	for index, year := range []int{2020, 2021, 2023} {
		_, err := fixture.client.ExecContext(t.Context(), "UPDATE segment_efforts SET started_at=$1 WHERE activity_id=$2",
			time.Date(year, 1, 5, 19, 5, 0, 0, time.UTC), references[index].ID)
		require.NoError(t, err)
	}
	require.NoError(t, segmentviews.New(fixture.client).CreateStandings(t.Context(), fixture.owner, id))

	return fixture, id, references
}

func readYears(t *testing.T, fixture segmentHistory, id uuid.UUID) models.SegmentYearlyPage {
	t.Helper()
	result, err := segmentviews.New(fixture.client).YearlyBests(t.Context(), fixture.owner, models.SegmentYearlyRequest{ID: id, Page: 1})
	require.NoError(t, err)

	return result
}
