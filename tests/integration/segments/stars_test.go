//go:build integration

package segments_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestStarsBelongToEachRiderAndLeaveTheDefinitionUnchanged(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)

	owner, rider := teststorage.User(t, client), teststorage.User(t, client)

	repository := segments.New(client)

	definition := segmentDefinition(t)

	saved, err := repository.Create(t.Context(), owner, definition)

	require.NoError(t, err)

	request := models.SegmentStarRequest{ID: saved.ID}

	request.Body.Starred = true

	_, err = repository.SetStar(t.Context(), rider, request)

	require.NoError(t, err)

	shared, err := repository.Get(t.Context(), rider, saved.ID)

	require.NoError(t, err)

	require.True(t, shared.Starred)

	creator, err := repository.Get(t.Context(), owner, saved.ID)

	require.NoError(t, err)

	require.False(t, creator.Starred)

	require.Equal(t, saved.SourceSHA256, shared.SourceSHA256)

	require.Equal(t, saved.Title, shared.Title)

	require.False(t, *shared.CanManage)

	request.Body.Starred = false

	_, err = repository.SetStar(t.Context(), rider, request)

	require.NoError(t, err)

	shared, err = repository.Get(t.Context(), rider, saved.ID)

	require.NoError(t, err)

	require.False(t, shared.Starred)
	assertStoredGeometry(t, client, saved.ID, definition.Points)
}
