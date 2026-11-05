//go:build integration

package activities_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type metadataFixture struct {
	client     *ent.Client
	objects    *bucket.Bucket
	repository *activities.Repository
	recordings *recordings.Repository
	steps      ingestion.Activities
	native     activity.Import
}

func newMetadataFixture(t *testing.T) metadataFixture {
	t.Helper()
	client := teststorage.Client(t)
	objects := objectstorage.Objects(t)
	data, err := os.ReadFile("../../../internal/recording/testdata/laps.tcx")
	require.NoError(t, err)
	source, err := objects.WriteRawActivity(t.Context(), teststorage.User(t, client), "original.tcx", activity.ExtensionTCX, data)
	require.NoError(t, err)
	repository, recorded := activities.NewRepository(client), recordings.New(client)
	return metadataFixture{
		client: client, objects: objects, repository: repository, recordings: recorded, native: source,
		steps: ingestion.Activities{Objects: objects, Recordings: recorded, Summaries: repository, Replacements: repository},
	}
}

func (fixture metadataFixture) linked(t *testing.T, title, sport string) activity.Import {
	t.Helper()
	source := fixture.native
	reference, err := fixture.objects.WriteMetadata(t.Context(), source.UserID, activity.SourceMetadata{
		Provider: activity.ProviderStrava, ActivityID: "123", OriginalSHA256: source.SHA256,
		ArchiveSHA256: strings.Repeat("f", 64), EntryPath: "activities/original.tcx", Title: title, SportType: sport,
		MovingSeconds: new(60.0), DistanceMeters: new(9999.0), ElapsedSeconds: new(9999.0),
	})
	require.NoError(t, err)
	source.Metadata = &reference
	return source
}

func (fixture metadataFixture) outputs(t *testing.T, source activity.Import, id string) {
	t.Helper()
	for _, step := range []func(context.Context, activity.Import, string) error{
		fixture.steps.CreateActivityDetail, fixture.steps.CreateActivitySummary, fixture.steps.CreateActivityRoute,
	} {
		require.NoError(t, step(t.Context(), source, id))
	}
}

func (fixture metadataFixture) importSource(t *testing.T, source activity.Import) activity.Reference {
	t.Helper()
	id, err := fixture.steps.CreateActivitySamples(t.Context(), source)
	require.NoError(t, err)
	fixture.outputs(t, source, id)
	selected, err := fixture.steps.SaveActivity(t.Context(), source, id)
	require.NoError(t, err)
	replacement, err := fixture.steps.PrepareMetadata(t.Context(), source, selected)
	require.NoError(t, err)
	if replacement.RecordingID == uuid.Nil {
		return selected
	}
	return fixture.replace(t, replacement)
}

func (fixture metadataFixture) replace(t *testing.T, replacement activity.Replacement) activity.Reference {
	t.Helper()
	id, err := fixture.steps.CreateReplacementSamples(t.Context(), replacement)
	require.NoError(t, err)
	fixture.outputs(t, replacement.Source, id)
	selected, err := fixture.steps.SaveReplacementActivity(t.Context(), replacement, id)
	require.NoError(t, err)
	return selected
}

func (fixture metadataFixture) read(t *testing.T, reference activity.Reference) activity.Recording {
	t.Helper()
	value, actual, err := fixture.recordings.Read(t.Context(), fixture.native, reference.RecordingID.String())
	require.NoError(t, err)
	require.Equal(t, reference, actual)
	return value
}
