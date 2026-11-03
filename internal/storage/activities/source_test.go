//go:build integration

package activities_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/internal/testutil/storage"
	"github.com/stretchr/testify/require"
)

func TestSelectedRecordingOwnsSourceDescriptorAndGuardsSourceIdentity(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)

	owner, other := teststorage.User(t, client), teststorage.User(t, client)

	id := publishPresentation(t, client, owner, activity.SportMountainBike, "a")

	selected, err := client.Activity.Get(t.Context(), id)
	require.NoError(t, err)

	stored := recordings.New(client)

	source := activity.Import{UserID: owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///a"}

	value, reference, err := stored.Read(t.Context(), source, selected.RecordingID.String())
	require.NoError(t, err)

	previous := value
	value.ParserVersion++

	value.Source.RawActivity, value.Source.OriginalFilename = "file:///canonical/a.fit", "Canonical.fit"

	next, err := teststorage.PublishRecording(t.Context(), stored, value)
	require.NoError(t, err)

	canonical := activity.Import(value.Source)

	header, nextReference, err := stored.Summary(t.Context(), canonical, next)
	require.NoError(t, err)

	repository := activities.NewRepository(client)
	require.NoError(t, repository.Save(t.Context(), header, nextReference))

	current, err := client.Activity.Query().WithRecording().Only(t.Context())
	require.NoError(t, err)
	require.Equal(t, canonical.RawActivity, current.Edges.Recording.SourceURI)
	require.Equal(t, canonical.OriginalFilename, current.Edges.Recording.OriginalFilename)
	require.NoError(t, repository.Save(t.Context(), previous, reference), "late old selection remains a no-op")

	foreign := header

	foreign.Source.UserID = other
	require.ErrorIs(t, repository.Save(t.Context(), foreign, nextReference), activity.ErrInvalidReference)

	_, err = client.ExecContext(t.Context(), "UPDATE activities SET user_pid=$1 WHERE id=$2", other, id)
	require.Error(t, err, "composite recording/owner/source foreign key remains enforced")

	_, err = client.ExecContext(t.Context(), "UPDATE activities SET sha256=$1 WHERE id=$2", strings.Repeat("b", 64), id)
	require.Error(t, err, "selection cannot name another original")
}
