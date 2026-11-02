package ingestion_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

func TestExtractionRestoresTemporalHeartbeatDetails(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"first.gpx": []byte("one"), "second.gpx": []byte("two")})))
	require.NoError(t, err)

	extractor := archive.New(objects)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var checkpoint archive.Checkpoint

	_, err = extractor.Resume(ctx, source,
		activity.ProviderGarmin, garminarchive.Extract, checkpoint, func(current archive.Checkpoint) {
			if current.Total == 1 {
				checkpoint = current

				cancel()
			}
		})
	require.ErrorIs(t, err, context.Canceled)

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestActivityEnvironment()
	env.SetHeartbeatDetails(checkpoint)

	steps := &ingestion.Activities{Archives: extractor}
	env.RegisterActivity(steps.ExtractGarmin)

	received := make(chan archive.Checkpoint, 1)

	env.SetOnActivityHeartbeatListener(func(_ *sdkactivity.Info, details converter.EncodedValues) {
		var current archive.Checkpoint
		if details.Get(&current) != nil {
			return
		}

		select {
		case received <- current:
		default:
		}
	})
	value, err := env.ExecuteActivity(steps.ExtractGarmin, source)
	require.NoError(t, err)

	var manifest activity.ArchiveManifest
	require.NoError(t, value.Get(&manifest))
	require.Equal(t, 2, manifest.Total)

	select {
	case current := <-received:
		require.Equal(t, checkpoint.Offset, current.Offset)
		require.Equal(t, 1, current.Total)
	case <-time.After(time.Second):
		t.Fatal("missing restored progress heartbeat")
	}
}

func TestInvalidHeartbeatIsNonRetryable(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestActivityEnvironment()
	env.SetHeartbeatDetails(archive.Checkpoint{Version: 99})

	steps := &ingestion.Activities{}
	env.RegisterActivity(steps.ExtractStrava)
	_, err := env.ExecuteActivity(steps.ExtractStrava, activity.Import{})

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.NonRetryable())
	require.Equal(t, "InvalidArchive", failure.Type())
}
