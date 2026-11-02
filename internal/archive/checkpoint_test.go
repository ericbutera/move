package archive_test

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	stravaarchive "github.com/ericbutera/move/internal/integrations/strava/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/stretchr/testify/require"
)

func TestExtractionResumesAtPageBoundaryAndFromOlderHeartbeat(t *testing.T) {
	t.Parallel()

	for _, offset := range []int{49, 50} {
		t.Run(fmt.Sprintf("offset %d", offset), func(t *testing.T) {
			t.Parallel()
			extractor, source, checkpoint := interruptedGarmin(t, offset)
			manifest, err := extractor.Resume(t.Context(), source, activity.ProviderGarmin, garminarchive.Extract, checkpoint,
				func(reference archive.CheckpointReference) {
					current, err := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
					require.NoError(t, err)
					require.GreaterOrEqual(t, current.Total, offset)
				})
			require.NoError(t, err)
			require.Equal(t, 51, manifest.Total)
			first, err := extractor.Batch(t.Context(), source, manifest, 0)
			require.NoError(t, err)
			last, err := extractor.Batch(t.Context(), source, manifest, first.Next)
			require.NoError(t, err)

			entries := slices.Concat(first.Entries, last.Entries)
			require.Len(t, entries, 51)

			for index, entry := range entries {
				require.Equal(t, index, entry.Index)
			}
		})
	}
}

func interruptedGarmin(t *testing.T, offset int) (*archive.Extractor, activity.Import, archive.CheckpointReference) {
	t.Helper()
	objects := storage.Objects(t)

	files := map[string][]byte{}
	for index := range 51 {
		files[fmt.Sprintf("%d.gpx", index)] = fmt.Appendf(nil, "source %d", index)
	}

	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, files)))
	require.NoError(t, err)

	extractor := archive.New(objects)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var saved archive.CheckpointReference

	_, err = extractor.Resume(ctx, source, activity.ProviderGarmin, garminarchive.Extract, archive.CheckpointReference{},
		func(reference archive.CheckpointReference) {
			current, readErr := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
			require.NoError(t, readErr)

			if current.Offset == offset {
				saved = reference
			}

			if current.Offset == 50 {
				cancel()
			}
		})
	require.ErrorIs(t, err, context.Canceled)
	state, err := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, saved)
	require.NoError(t, err)
	require.Len(t, state.Pending, offset%50)
	require.Len(t, state.Pages, offset/50)

	return extractor, source, saved
}

func TestGarminResumeSkipsCompletedNestedParts(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	files := map[string][]byte{
		"DI_CONNECT/DI-Connect-Uploaded-Files/UploadedFiles_0.zip": fixtures.ZIP(t, map[string][]byte{
			"ride.gpx": []byte("first"), "health.fit": fixtures.FIT(t, typedef.FileMonitoringA),
		}),
		"DI_CONNECT/DI-Connect-Uploaded-Files/UploadedFiles_1.zip": fixtures.ZIP(t, map[string][]byte{
			"next.gpx": []byte("second"),
		}),
	}
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "garmin.zip", bytes.NewReader(fixtures.ZIP(t, files)))
	require.NoError(t, err)

	extractor := archive.New(objects)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var saved archive.CheckpointReference

	_, err = extractor.Resume(ctx, source, activity.ProviderGarmin, garminarchive.Extract, saved,
		func(reference archive.CheckpointReference) {
			current, readErr := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
			require.NoError(t, readErr)

			if current.Part == 1 {
				saved = reference

				cancel()
			}
		})
	require.ErrorIs(t, err, context.Canceled)
	state, err := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, saved)
	require.NoError(t, err)
	require.Equal(t, 1, state.Total)
	require.Equal(t, 1, state.Skipped)
	require.Equal(t, 2, state.CompletedEntries)
	manifest, err := extractor.Resume(t.Context(), source, activity.ProviderGarmin, garminarchive.Extract, saved,
		func(reference archive.CheckpointReference) {
			current, readErr := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
			require.NoError(t, readErr)
			require.GreaterOrEqual(t, current.Part, 1, "must not reopen the completed part")
		})
	require.NoError(t, err)
	require.Equal(t, 2, manifest.Total)
	require.Equal(t, 1, manifest.Skipped)
}

func TestStravaResumePreservesMissingOriginalOutcomeAndLinkedMetadata(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	csv := "Activity ID,Activity Name,Activity Type,Filename\n1,First,Ride,activities/1.gpx\n" +
		"2,Manual,Ride,\n3,Last,Virtual Ride,activities/3.gpx\n"
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "strava.zip", bytes.NewReader(fixtures.ZIP(t,
		map[string][]byte{
			"activities.csv": []byte(csv), "activities/1.gpx": []byte("first"),
			"activities/3.gpx": []byte("last"),
		})))
	require.NoError(t, err)

	extractor := archive.New(objects)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var saved archive.CheckpointReference

	_, err = extractor.Resume(ctx, source,
		activity.ProviderStrava, stravaarchive.Extract, saved, func(reference archive.CheckpointReference) {
			current, readErr := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderStrava, reference)
			require.NoError(t, readErr)

			if current.Offset == 2 {
				saved = reference

				cancel()
			}
		})
	require.ErrorIs(t, err, context.Canceled)
	state, err := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderStrava, saved)
	require.NoError(t, err)
	require.Equal(t, 2, state.Offset)
	manifest, err := extractor.Resume(t.Context(), source, activity.ProviderStrava, stravaarchive.Extract, saved, nil)
	require.NoError(t, err)
	require.Equal(t, 3, manifest.Total)
	batch, err := extractor.Batch(t.Context(), source, manifest, 0)
	require.NoError(t, err)
	require.Equal(t, "No original file is supplied for this activity", batch.Entries[1].Error)
	metadata, err := objects.ReadMetadata(t.Context(), activity.Import(*batch.Entries[2].Source))
	require.NoError(t, err)
	require.Equal(t, "3", metadata.ActivityID)
	require.Equal(t, "Last", metadata.Title)

	source.SHA256 = "different-source"
	_, err = extractor.Resume(t.Context(), source, activity.ProviderStrava, stravaarchive.Extract, saved, nil)
	require.ErrorIs(t, err, archive.ErrInvalidArchive)
}
