package ingestion_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

func TestArchiveActivityResumesFromInputWithoutHeartbeatState(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"first.gpx": []byte("one"), "second.gpx": []byte("two")})))
	require.NoError(t, err)

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestActivityEnvironment()
	steps := &ingestion.Activities{Archives: archive.New(objects)}
	env.RegisterActivity(steps.ReadGarminArchive)
	value, err := env.ExecuteActivity(steps.ReadGarminArchive, source, activity.ArchivePosition{Index: 1})
	require.NoError(t, err)

	var batch activity.ArchiveBatch
	require.NoError(t, value.Get(&batch))
	require.Len(t, batch.Entries, 1)
	require.Equal(t, 1, batch.Entries[0].Index)
	require.Equal(t, 2, batch.Next.Index)
	require.True(t, batch.Done)
}

func TestStravaArchiveActivityUsesTheSameBatchContract(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "strava.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{
			"activities.csv":      []byte("Activity ID,Activity Name,Activity Type,Filename\n1,Ride,Ride,activities/ride.gpx\n"),
			"activities/ride.gpx": []byte("native"),
		})))
	require.NoError(t, err)

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestActivityEnvironment()
	steps := &ingestion.Activities{Archives: archive.New(objects)}
	env.RegisterActivity(steps.ReadStravaArchive)
	value, err := env.ExecuteActivity(steps.ReadStravaArchive, source, activity.ArchivePosition{})
	require.NoError(t, err)

	var batch activity.ArchiveBatch
	require.NoError(t, value.Get(&batch))
	require.Len(t, batch.Entries, 1)
	require.True(t, batch.Done)
	require.NotNil(t, batch.Entries[0].Source.Metadata)
}

func TestOversizedArchiveArgumentsAreRejectedBeforeStorage(t *testing.T) {
	t.Parallel()

	steps := &ingestion.Activities{}
	_, err := steps.ReadGarminArchive(t.Context(), activity.Import{
		RawActivity: strings.Repeat("x", activity.MaxArchivePayloadBytes),
	}, activity.ArchivePosition{})

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.NonRetryable())
	require.Equal(t, "InvalidArchive", failure.Type())
	_, err = steps.RecordArchiveBatch(t.Context(), activity.ArchiveReportBatch{
		Items: []activity.ArchiveItemResult{{Filename: strings.Repeat("x", activity.MaxArchivePayloadBytes)}},
	})
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.NonRetryable())
	require.Equal(t, "InvalidArchive", failure.Type())
}
