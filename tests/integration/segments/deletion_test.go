//go:build integration

package segments_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestDeletionRetryPreservesLaterUploadOfTheSameSource(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	repository := segments.New(client)
	definition := segmentDefinition(t)
	saved, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	reference := saved.Reference(owner)
	require.NoError(t, repository.Delete(t.Context(), reference))
	require.NoError(t, repository.Delete(t.Context(), reference), "lost commit response must be retryable")
	reuploaded, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	require.NotEqual(t, reference.ID, reuploaded.ID)
	require.True(t, reuploaded.CreatedAt.After(reference.CreatedAt))
	require.NoError(t, repository.Delete(t.Context(), reference))
	current, err := repository.Get(t.Context(), owner, reuploaded.ID)
	require.NoError(t, err)
	require.Equal(t, reuploaded, current)
	require.NoError(t, repository.Delete(t.Context(), reuploaded.Reference(owner)))
	_, err = repository.Get(t.Context(), owner, reuploaded.ID)
	require.ErrorIs(t, err, segment.ErrNotFound)
}

func TestDeletionRejectsIncompleteReferenceAndPreservesDefinition(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	repository := segments.New(client)
	saved, err := repository.Create(t.Context(), owner, segmentDefinition(t))
	require.NoError(t, err)
	incomplete := saved.Reference(owner)
	incomplete.CreatedAt = time.Time{}
	require.ErrorIs(t, repository.Delete(t.Context(), incomplete), segment.ErrInvalidReference)
	current, err := repository.Get(t.Context(), owner, saved.ID)
	require.NoError(t, err)
	require.Equal(t, saved, current)
}

func segmentDefinition(t *testing.T) segment.Definition {
	t.Helper()
	data, err := os.ReadFile("../../../internal/segment/testdata/route.gpx")
	require.NoError(t, err)
	definition, err := segment.Decode(t.Context(), "route.gpx", data)
	require.NoError(t, err)
	definition.SHA256, definition.SourceURI = strings.Repeat("a", 64), "file:///original.gpx"
	return definition
}
