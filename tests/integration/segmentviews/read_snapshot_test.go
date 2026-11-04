//go:build integration

package segmentviews_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestEffortCountAndPageShareASnapshotDuringDeletion(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	fixture := segmentHistory{client: connection.Client, owner: teststorage.User(t, connection.Client)}
	reference := fixture.record(t, 1, 30, "a")
	definition := fixture.segment(t, "d", reference)
	request := models.SegmentEffortsRequest{ID: definition, Page: 1, Sort: "fastest"}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	measured, called := duringQuery(connection, "SELECT e.id,e.activity_id,COALESCE", func() {
		require.NoError(t, activities.NewRepository(fixture.client).Delete(ctx, fixture.owner, reference.ID))
	})
	page, err := segmentviews.New(measured).Efforts(ctx, fixture.owner, request)
	require.NoError(t, err)
	require.True(t, *called)
	require.Equal(t, 1, page.Total)
	require.Len(t, page.Efforts, 1)
	after, err := segmentviews.New(fixture.client).Efforts(ctx, fixture.owner, request)
	require.NoError(t, err)
	require.Zero(t, after.Total)
	require.Empty(t, after.Efforts)
}

func TestComparisonKeepsHeadersAndPointsInOneSnapshot(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	fixture := segmentHistory{client: connection.Client, owner: teststorage.User(t, connection.Client)}
	reference := fixture.record(t, 1, 30, "a")
	definition := fixture.segment(t, "d", reference)
	before := fixture.comparison(t, definition)
	request := models.SegmentComparisonRequest{ID: definition, Efforts: before.ID.String()}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	measured, called := duringQuery(connection, "FROM segment_effort_points", func() {
		require.NoError(t, activities.NewRepository(fixture.client).Delete(ctx, fixture.owner, reference.ID))
	})
	comparison, err := segmentviews.New(measured).Comparison(ctx, fixture.owner, request)
	require.NoError(t, err)
	require.True(t, *called)
	require.Equal(t, []segment.Attempt{before}, comparison.Efforts)
	_, err = segmentviews.New(fixture.client).Comparison(ctx, fixture.owner, request)
	require.ErrorIs(t, err, segment.ErrNotFound)
}

func duringQuery(connection *database.Connection, fragment string, change func()) (*ent.Client, *bool) {
	called := new(false)
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, connection.SQLDB)),
		ent.Debug(), ent.Log(func(values ...any) {
			if !*called && strings.Contains(fmt.Sprint(values...), fragment) {
				*called = true
				change()
			}
		}))
	return client, called
}
