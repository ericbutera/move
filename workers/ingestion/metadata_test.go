package ingestion_test

import (
	"context"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

type replacementStore struct {
	current activity.Replacement
	err     error
}

func (store *replacementStore) ReplacementSource(context.Context, uuid.UUID, uuid.UUID) (activity.Replacement, error) {
	return store.current, store.err
}

func (*replacementStore) Replace(context.Context, activity.Recording, activity.Reference, activity.Reference) error {
	return nil
}

func metadataSteps() (*ingestion.Activities, activity.Import, *replacementStore) {
	source := activity.Import{
		UserID: uuid.New(), SHA256: strings.Repeat("a", 64), RawActivity: "file:///native.tcx",
		OriginalFilename: "later.tcx",
		Metadata:         &activity.ObjectReference{URI: "file:///metadata.json", SHA256: strings.Repeat("b", 64)},
	}
	original := source
	original.Metadata = nil
	original.OriginalFilename = "first.tcx"
	store := &replacementStore{current: activity.Replacement{Source: original, Expected: activity.Reference{
		ID: source.ActivityID(), UserID: source.UserID, RecordingID: uuid.New(), SHA256: strings.Repeat("c", 64),
	}}}
	steps := &ingestion.Activities{Replacements: store, Objects: &objects{metadata: activity.SourceMetadata{
		Provider: activity.ProviderStrava, ActivityID: "123", OriginalSHA256: source.SHA256,
	}}}

	return steps, source, store
}

func TestLateMetadataUsesGuardedReplacementWithStableRetryIdentity(t *testing.T) {
	t.Parallel()

	steps, source, store := metadataSteps()
	replacement, err := steps.PrepareMetadata(t.Context(), source, store.current.Expected)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, replacement.RecordingID)
	require.Equal(t, store.current.Expected, replacement.Expected)
	require.Equal(t, "first.tcx", replacement.Source.OriginalFilename)
	require.Equal(t, source.Metadata, replacement.Source.Metadata)
	require.NotEqual(t, replacement.Expected.RecordingID, replacement.RecordingID)
	again, err := steps.PrepareMetadata(t.Context(), source, store.current.Expected)
	require.NoError(t, err)
	require.Equal(t, replacement, again)
}

func TestMetadataKeepsExistingProviderEvidence(t *testing.T) {
	t.Parallel()

	steps, source, store := metadataSteps()
	store.current.Source.Metadata = &activity.ObjectReference{URI: "file:///first.json", SHA256: strings.Repeat("d", 64)}
	replacement, err := steps.PrepareMetadata(t.Context(), source, store.current.Expected)
	require.NoError(t, err)
	require.Empty(t, replacement)
}

func TestMetadataRejectsWrongOriginalAndStaleSelection(t *testing.T) {
	t.Parallel()

	for _, change := range []func(*activity.Import, *replacementStore){
		func(source *activity.Import, _ *replacementStore) { source.UserID = uuid.New() },
		func(source *activity.Import, _ *replacementStore) { source.SHA256 = strings.Repeat("d", 64) },
		func(source *activity.Import, _ *replacementStore) { source.RawActivity = "file:///other.tcx" },
		func(source *activity.Import, _ *replacementStore) { source.SourceID = "another" },
		func(_ *activity.Import, store *replacementStore) { store.current.Expected.RecordingID = uuid.New() },
	} {
		steps, source, store := metadataSteps()
		expected := store.current.Expected
		change(&source, store)
		_, err := steps.PrepareMetadata(t.Context(), source, expected)

		var failure *temporal.ApplicationError
		require.ErrorAs(t, err, &failure)
		require.True(t, failure.NonRetryable())
	}
}

func TestSaveReturnsSelectedRecordingAfterDuplicateNativeImport(t *testing.T) {
	t.Parallel()

	selected := activity.Reference{RecordingID: uuid.New()}
	storage := &objects{reference: activity.Reference{RecordingID: uuid.New()}}
	steps := ingestion.Activities{Recordings: storage, Summaries: &summaries{selected: selected}}
	actual, err := steps.SaveActivity(t.Context(), activity.Import{}, storage.reference.RecordingID.String())
	require.NoError(t, err)
	require.Equal(t, selected, actual)
}

func TestMetadataRequiresVerifiedProviderOriginalRelation(t *testing.T) {
	t.Parallel()

	steps, source, store := metadataSteps()
	steps.Objects = &objects{metadata: activity.SourceMetadata{
		Provider: activity.ProviderStrava, ActivityID: "123", OriginalSHA256: strings.Repeat("d", 64),
	}}
	_, err := steps.PrepareMetadata(t.Context(), source, store.current.Expected)

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.NonRetryable())
}

func TestUnlinkedImportDoesNotReadMetadataOrPrepareReplacement(t *testing.T) {
	t.Parallel()

	steps := ingestion.Activities{}
	replacement, err := steps.PrepareMetadata(t.Context(), activity.Import{}, activity.Reference{})
	require.NoError(t, err)
	require.Empty(t, replacement)
}
