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
	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderGarmin)
	steps := &ingestion.Activities{Archives: extractor}
	env.RegisterActivity(steps.ReadGarminArchive)
	value, err := env.ExecuteActivity(steps.ReadGarminArchive, source, workspace, activity.ArchivePosition{Index: 1})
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
	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderStrava)
	steps := &ingestion.Activities{Archives: extractor}
	env.RegisterActivity(steps.ReadStravaArchive)
	value, err := env.ExecuteActivity(steps.ReadStravaArchive, source, workspace, activity.ArchivePosition{})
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
	}, activity.ArchiveWorkspace{}, activity.ArchivePosition{})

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

func TestArchivePreparationAndCleanupActivitiesShareOneScopedWorkspace(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"ride.gpx": []byte("native")})))
	require.NoError(t, err)

	workspace := activity.ArchiveWorkspace{ID: source.SHA256}
	steps := &ingestion.Activities{Archives: archive.New(objects, t.TempDir())}

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestActivityEnvironment()
	env.RegisterActivity(steps.PrepareArchive)
	env.RegisterActivity(steps.CleanupArchive)
	env.RegisterActivity(steps.ReadGarminArchive)
	_, err = env.ExecuteActivity(steps.PrepareArchive, activity.PrepareArchiveRequest{
		Source: source, Workspace: workspace, Provider: activity.ProviderGarmin,
	})
	require.NoError(t, err)
	value, err := env.ExecuteActivity(steps.ReadGarminArchive, source, workspace, activity.ArchivePosition{})
	require.NoError(t, err)

	var batch activity.ArchiveBatch
	require.NoError(t, value.Get(&batch))
	require.Len(t, batch.Entries, 1)

	_, err = env.ExecuteActivity(steps.CleanupArchive, source, workspace)
	require.NoError(t, err)
	_, err = env.ExecuteActivity(steps.CleanupArchive, source, workspace)
	require.NoError(t, err)
}
