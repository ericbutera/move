//go:build integration

package segmentviews_test

import (
	"os"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestMatchingSummaryMigrationRequiresExplicitPublication(t *testing.T) {
	t.Parallel()
	connection, fixture := newCountFixture(t)
	before := readCountsAnalysis(t, fixture, 1)
	provider, err := goose.NewProvider(goose.DialectPostgres, connection.SQLDB,
		os.DirFS("../../../internal/migration/migrations"))
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611040012, false)
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611040012, true)
	require.NoError(t, err)
	require.Equal(t, "pending", readCountsAnalysis(t, fixture, 1).Status.Segments)
	fixture.publishReadiness(t)
	require.Equal(t, before, readCountsAnalysis(t, fixture, 1))
}
