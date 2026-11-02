package recordings_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestPublicationIdentityAcrossRenamedAndOverlappingImports(t *testing.T) {
	t.Parallel()

	value := activity.Recording{SchemaVersion: 3, ParserVersion: 3, Source: activity.Source{
		UserID: uuid.New(), SHA256: strings.Repeat("a", 64), OriginalFilename: "native.fit",
	}}
	first, err := recordings.Identify(value)
	require.NoError(t, err)

	value.Source.OriginalFilename = "renamed.fit"
	value.Source.Metadata = &activity.ObjectReference{URI: "file:///source.json", SHA256: strings.Repeat("b", 64)}
	second, err := recordings.Identify(value)
	require.NoError(t, err)
	require.Equal(t, first.RecordingID, second.RecordingID)
	require.NotEqual(t, first.SHA256, second.SHA256, "output integrity still describes the exact stored snapshot")

	value.ParserVersion++
	newer, err := recordings.Identify(value)
	require.NoError(t, err)
	require.NotEqual(t, first.RecordingID, newer.RecordingID)
	require.Equal(t, first.ID, newer.ID)

	value.SchemaVersion = 2
	legacy, err := recordings.Identify(value)
	require.NoError(t, err)
	require.Equal(t, uuid.NewSHA1(legacy.ID, []byte(legacy.SHA256)), legacy.RecordingID)
}
