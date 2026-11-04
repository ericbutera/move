//go:build integration

package segmentviews_test

import (
	"os"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestStandingsMigrationPreservesExistingFactsAndRequiresExplicitSummaryPublication(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	fixture := segmentHistory{client: connection.Client, owner: teststorage.User(t, connection.Client)}
	definition := fixture.segment(t, "d", fixture.record(t, 1, 30, "a"))
	before := fixture.efforts(t, definition)
	provider, err := goose.NewProvider(goose.DialectPostgres, connection.SQLDB,
		os.DirFS("../../../internal/migration/migrations"))
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611040010, false)
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611040010, true)
	require.NoError(t, err)
	require.Nil(t, savedStatistics(t, fixture, definition))
	page, err := segmentviews.New(fixture.client).Efforts(t.Context(), fixture.owner,
		models.SegmentEffortsRequest{ID: definition, Page: 1, Sort: "fastest", From: "2026-11-01T00:00:00Z"})
	require.NoError(t, err)
	require.Equal(t, before, page.Efforts)
	require.Equal(t, 1, page.Total)
	fixture.refresh(t, definition)
	requireSummary(t, fixture, definition, 1, 1, new(30.0))
}
