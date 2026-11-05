package ingestion_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/stretchr/testify/require"
)

func TestStravaAppUploadUsesSharedStagesAndDecodesOnce(t *testing.T) {
	t.Parallel()

	storage := &objects{raw: fixtures.StravaAppUpload()}
	steps := ingestion.Activities{Objects: storage, Recordings: storage}
	createOutputs(t, &steps, activity.Import{RawActivity: "file:///fixture.json"})
	require.Equal(t, 1, storage.reads)
	require.Equal(t, 1, storage.writes)
	require.Len(t, storage.recording.Samples, 4)
	require.Equal(t, activity.SportHike, storage.recording.Summary.Sport)
	require.Equal(t, new(30.0), storage.recording.Summary.Metrics.Distance)
	require.NotNil(t, storage.recording.Summary.Metrics.Ascent)
}
