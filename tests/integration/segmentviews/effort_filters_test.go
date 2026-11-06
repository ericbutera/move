//go:build integration

package segmentviews_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestEffortPagesFilterExactEffortTimesAndCountGeneratedFacts(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	fixture := exactEffortHistory(t, connection.Client)
	counts := []string{}
	measured := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, connection.SQLDB)),
		ent.Debug(), ent.Log(func(values ...any) {
			query := fmt.Sprint(values...)
			if strings.Contains(query, "SELECT count(*) FROM segment_") {
				counts = append(counts, query)
			}
		}))
	for _, sort := range []string{"recent", "fastest", "awards"} {
		requireExactEffortPage(t, segmentviews.New(measured), fixture, sort)
	}
	require.Len(t, counts, 6)
	for index, table := range []string{"segment_efforts", "segment_standings", "segment_awards"} {
		require.Contains(t, counts[index*2], "FROM "+table+" e")
		require.NotContains(t, counts[index*2], "JOIN")
	}
}

type datedEfforts struct {
	first, second activity.Reference
	definition    uuid.UUID
	secondAt      *time.Time
}

func exactEffortHistory(t *testing.T, client *ent.Client) datedEfforts {
	t.Helper()
	fixture := segmentHistory{client: client, owner: teststorage.User(t, client)}
	first := fixture.record(t, 1, 30, "a")
	second := fixtureRecording(fixture.owner, 1, 20, "b")
	second.Summary.StartedAt = new(second.Summary.StartedAt.Add(-time.Hour))
	for index := range second.Samples {
		second.Samples[index].Time = new(second.Samples[index].Time.Add(time.Nanosecond))
	}
	secondRef := publishValue(t, fixture.client, second)
	definition := fixture.segment(t, "d", first, secondRef)
	return datedEfforts{first: first, second: secondRef, definition: definition, secondAt: second.Samples[0].Time}
}

func requireExactEffortPage(t *testing.T, views *segmentviews.Repository, fixture datedEfforts, sort string) {
	t.Helper()
	request := models.SegmentEffortsRequest{
		ID: fixture.definition, Page: 1, Sort: models.SegmentEffortSort(sort),
		From: "2026-11-01T12:00:00.000000001Z", To: "2026-11-01T12:00:00.000000002Z",
	}
	page, err := views.Efforts(t.Context(), fixture.first.UserID, request)
	require.NoError(t, err)
	require.Equal(t, 1, page.Total)
	require.Len(t, page.Efforts, 1)
	require.Equal(t, fixture.second.ID, page.Efforts[0].ActivityID)
	require.Equal(t, fixture.secondAt, page.Efforts[0].StartedAt)
	request.From, request.To = "", request.From
	page, err = views.Efforts(t.Context(), fixture.first.UserID, request)
	require.NoError(t, err)
	require.Equal(t, 1, page.Total)
	require.Len(t, page.Efforts, 1)
	require.Equal(t, fixture.first.ID, page.Efforts[0].ActivityID)
}
