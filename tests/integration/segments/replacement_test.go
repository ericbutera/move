//go:build integration

package segments_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestRouteReplacementAndEditorCannotChangeUploadedDefinitions(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	repository := segments.New(client)
	original := segmentDefinition(t)
	saved, err := repository.Create(t.Context(), owner, original)
	require.NoError(t, err)

	replacement := original
	replacement.SHA256 = strings.Repeat("b", 64)
	replacement.Title = "Replacement"
	require.ErrorIs(t, repository.Replace(t.Context(), saved.Reference(owner), replacement), segment.ErrImmutable)
	_, err = repository.EditBuilder(t.Context(), owner, models.SegmentRequest{ID: saved.ID})
	require.ErrorIs(t, err, segment.ErrImmutable)
	current, err := repository.Get(t.Context(), owner, saved.ID)
	require.NoError(t, err)
	require.Equal(t, saved, current)
	assertStoredGeometry(t, client, saved.ID, original.Points)

	distinct, err := repository.Create(t.Context(), owner, replacement)
	require.NoError(t, err)
	require.NotEqual(t, saved.ID, distinct.ID)
}
