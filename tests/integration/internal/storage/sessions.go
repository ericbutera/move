//go:build integration

package storage

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/stretchr/testify/require"
)

func NativeSessions(t *testing.T, client *ent.Client, file *filedef.Activity) (activity.Recording, activity.Reference) {
	t.Helper()
	data := fitfixtures.EncodeSessions(t, file, true)
	source, err := objectstorage.Objects(t).WriteRawActivity(t.Context(), User(t, client), "sessions.fit", ".fit", data)
	require.NoError(t, err)
	value, err := fit.DecodeSamples(t.Context(), bytes.NewReader(data), source)
	require.NoError(t, err)
	saved, reference := CompleteRecording(t, recordings.New(client), value)
	require.Equal(t, value.Sessions, saved.Sessions)
	require.Equal(t, append([]activity.Sample{}, value.Samples...), saved.Samples)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), saved, reference))
	return saved, reference
}
