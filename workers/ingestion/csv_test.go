package ingestion_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/stretchr/testify/require"
)

func TestSummaryCSVUsesExistingStagesWithoutInventedSamples(t *testing.T) {
	t.Parallel()

	storage := &objects{raw: fixtures.StravaSummaryCSV()}
	steps := ingestion.Activities{Objects: storage, Recordings: storage}
	createOutputs(t, &steps, activity.Import{RawActivity: "file:///summary.csv"})
	require.Equal(t, 1, storage.reads)
	require.Equal(t, 1, storage.writes)
	require.Empty(t, storage.recording.Samples)
	require.Equal(t, new(2400.0), storage.recording.Summary.Metrics.Distance)
	require.Equal(t, "strava/archive", storage.recording.Summary.Metrics.Provenance["distance"])
}
