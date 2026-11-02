package ingestion_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strconv"
	"strings"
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

	for _, legacy := range []bool{false, true} {
		t.Run(strconv.FormatBool(legacy), func(t *testing.T) {
			t.Parallel()
			objects := storage.Objects(t)
			source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
				bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"first.gpx": []byte("one"), "second.gpx": []byte("two")})))
			require.NoError(t, err)

			extractor := archive.New(objects)

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			var checkpoint archive.CheckpointReference

			_, err = extractor.Resume(ctx, source, activity.ProviderGarmin, garminarchive.Extract,
				checkpoint, func(reference archive.CheckpointReference) {
					current, readErr := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
					require.NoError(t, readErr)

					if current.Total == 1 {
						checkpoint = reference

						cancel()
					}
				})
			require.ErrorIs(t, err, context.Canceled)
			state, err := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, checkpoint)
			require.NoError(t, err)

			var suite testsuite.WorkflowTestSuite

			env := suite.NewTestActivityEnvironment()
			if legacy {
				env.SetHeartbeatDetails(state)
			} else {
				env.SetHeartbeatDetails(checkpoint)
			}

			steps := &ingestion.Activities{Archives: extractor}
			env.RegisterActivity(steps.ExtractGarmin)

			received := make(chan archive.CheckpointReference, 1)

			env.SetOnActivityHeartbeatListener(func(_ *sdkactivity.Info, details converter.EncodedValues) {
				var reference archive.CheckpointReference
				require.NoError(t, details.Get(&reference))
				data, encodeErr := json.Marshal(reference)
				require.NoError(t, encodeErr)
				require.LessOrEqual(t, len(data), archive.MaxHeartbeatBytes)
				require.Equal(t, 2, reference.Version)

				select {
				case received <- reference:
				default:
				}
			})
			value, err := env.ExecuteActivity(steps.ExtractGarmin, source)
			require.NoError(t, err)

			var manifest activity.ArchiveManifest
			require.NoError(t, value.Get(&manifest))
			require.Equal(t, 2, manifest.Total)

			select {
			case reference := <-received:
				current, readErr := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
				require.NoError(t, readErr)
				require.Equal(t, state.Offset, current.Offset)
				require.Equal(t, 1, current.Total)
			case <-time.After(time.Second):
				t.Fatal("missing restored progress heartbeat")
			}
		})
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

func TestOversizedReportInputIsRejectedBeforeStorage(t *testing.T) {
	t.Parallel()

	steps := ingestion.Activities{}
	_, err := steps.RecordArchiveBatch(t.Context(), activity.ArchiveReportBatch{
		Version: 1, Items: []activity.ArchiveItemResult{{Filename: strings.Repeat("x", activity.MaxArchivePayloadBytes)}},
	})

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.NonRetryable())
	require.Equal(t, "InvalidArchive", failure.Type())
}
