//go:build integration

package activities_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestRepeatedAnalysisStatusDoesNotRewriteTheActivity(t *testing.T) {
	fixture := newProviderActivity(t)
	writers := map[string]func(context.Context, activity.Reference, string) error{
		"views_error":            fixture.repository.RecordViewFailure,
		"matching_error":         fixture.repository.RecordMatchingFailure,
		"fitness_error":          fixture.repository.RecordFitnessFailure,
		"climbs_error":           fixture.repository.RecordClimbFailure,
		"heart_rate_zones_error": fixture.repository.RecordHeartRateZoneFailure,
	}
	for column, write := range writers {
		t.Run(column, func(t *testing.T) {
			before := failureTuple(t, fixture, column)
			for _, message := range []string{"", "Failed", "Failed", "", ""} {
				require.NoError(t, write(t.Context(), fixture.first, message))
				after := failureTuple(t, fixture, column)
				require.Equal(t, message, after.message)
				require.Equal(t, before.message == message, before.tuple == after.tuple,
					"only an actual status transition should write a new PostgreSQL row")
				before = after
			}
		})
	}
}

type failureRow struct{ tuple, message string }

func failureTuple(t *testing.T, fixture providerActivity, column string) failureRow {
	t.Helper()
	// The columns are fixed by the test cases above; ctid identifies an actual tuple write.
	rows, err := fixture.client.QueryContext(t.Context(),
		"SELECT ctid::text,COALESCE("+column+",'') FROM activities WHERE id=$1", fixture.first.ID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var result failureRow
	require.NoError(t, rows.Scan(&result.tuple, &result.message))
	require.NoError(t, rows.Err())
	return result
}
