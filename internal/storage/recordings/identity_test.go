package recordings_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRecordingIdentityAcrossRenamedAndOverlappingImports(t *testing.T) {
	t.Parallel()

	value := activity.Recording{
		Source: activity.Source{
			UserID: uuid.New(), SHA256: strings.Repeat("a", 64), OriginalFilename: "native.fit",
		},
	}
	first, err := recordings.Identify(value)
	require.NoError(t, err)

	value.Source.OriginalFilename = "renamed.fit"
	value.Source.Metadata = &activity.ObjectReference{URI: "file:///source.json", SHA256: strings.Repeat("b", 64)}
	second, err := recordings.Identify(value)
	require.NoError(t, err)
	require.Equal(t, first.RecordingID, second.RecordingID)
	require.NotEqual(t, first.SHA256, second.SHA256, "output integrity still describes the exact stored snapshot")

	value.Source.SHA256 = strings.Repeat("c", 64)
	different, err := recordings.Identify(value)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, different.ID)
	require.NotEqual(t, first.RecordingID, different.RecordingID)
}

func TestReplacementUsesAnExplicitSnapshotWithoutChangingSourceIdentityOrChecksum(t *testing.T) {
	t.Parallel()

	value := activity.Recording{Source: activity.Source{UserID: uuid.New(), SHA256: strings.Repeat("a", 64)}}
	first, err := recordings.Identify(value)
	require.NoError(t, err)

	value.SnapshotID = uuid.New()
	replacement, err := recordings.Identify(value)
	require.NoError(t, err)
	require.Equal(t, first.ID, replacement.ID)
	require.Equal(t, first.SHA256, replacement.SHA256)
	require.Equal(t, value.SnapshotID, replacement.RecordingID)
	require.NotEqual(t, first.RecordingID, replacement.RecordingID)
}

func TestProviderUpdatesKeepActivityIdentityAndDistinctOriginals(t *testing.T) {
	t.Parallel()

	value := activity.Recording{Source: activity.Source{
		UserID: uuid.New(),
		Source: "strava", SourceID: "12",
		SHA256: strings.Repeat("a",
			64),
	}}
	first, err := recordings.Identify(value)
	require.NoError(t, err)

	value.Source.SHA256 = strings.Repeat("b", 64)
	second, err := recordings.Identify(value)
	require.NoError(t, err)
	require.Equal(t, first.ID, second.ID)
	require.NotEqual(t, first.RecordingID, second.RecordingID)
	require.NotEqual(t, first.SHA256, second.SHA256)
}

func TestRepeatedProviderBytesReuseTheRecordingAcrossDeliveries(t *testing.T) {
	t.Parallel()

	value := activity.Recording{Source: activity.Source{
		UserID: uuid.New(),
		Source: "strava", SourceID: "12",
		SHA256: strings.Repeat("a",
			64),
	}}
	first, err := recordings.Identify(value)
	require.NoError(t, err)

	value.Source.OriginalFilename = "redelivered.json"
	second, err := recordings.Identify(value)
	require.NoError(t, err)
	require.Equal(t, first.RecordingID, second.RecordingID)
}
