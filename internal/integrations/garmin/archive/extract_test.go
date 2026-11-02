package archive_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	"github.com/ericbutera/move/internal/recording/fit"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/stretchr/testify/require"
)

func TestGarminNestedPartsSkipHealthAndKeepNativeValues(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	part := fixtures.ZIP(t, map[string][]byte{
		"123_ACTIVITY.fit":   fixtures.FIT(t, typedef.FileActivity),
		"456_MONITORING.fit": fixtures.FIT(t, typedef.FileMonitoringA),
	})
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "garmin.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{
			"DI_CONNECT/DI-Connect-Uploaded-Files/UploadedFiles_0.zip": part,
			"DI_CONNECT/DI-Connect-Fitness/summarizedActivities.json":  []byte(`[{"name":"Edited title"}]`),
		})))
	require.NoError(t, err)

	extractor := archive.New(objects)
	manifest, err := extractor.Extract(t.Context(), source, activity.ProviderGarmin, garminarchive.Extract)
	require.NoError(t, err)
	require.Equal(t, 1, manifest.Total)
	require.Equal(t, 1, manifest.Skipped)
	batch, err := extractor.Batch(t.Context(), source, manifest, 0)
	require.NoError(t, err)

	retained := batch.Entries[0].Source
	require.NotNil(t, retained)
	require.Nil(t, retained.Metadata, "Garmin summaries must not be associated by a guess")
	raw, err := objects.ReadRawActivity(t.Context(), activity.Import(*retained))
	require.NoError(t, err)
	result, err := fit.Decode(t.Context(), bytes.NewReader(raw), activity.Import(*retained))
	require.NoError(t, err, "an unavailable Activity.num_sessions must not reject one actual session")
	require.Equal(t, activity.SportMountainBike, result.Summary.Sport)
	require.NotEqual(t, "Edited title", result.Summary.Title)
}
