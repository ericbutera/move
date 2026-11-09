//go:build integration

package segments_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRegenerationSelectionResolvesOwnedReferencesAndRejectsForeignOrMissingIDs(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := segments.New(client)
	definition := segmentDefinition(t)
	saved, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	foreign, err := repository.Create(t.Context(), other, definition)
	require.NoError(t, err)
	references, err := repository.RegenerationReferences(t.Context(), owner, []uuid.UUID{saved.ID})
	require.NoError(t, err)
	require.Len(t, references, 1)
	expected := saved.Reference(owner)
	expected.Rematch = true
	require.Equal(t, expected, references[0])
	for _, ids := range [][]uuid.UUID{{saved.ID, foreign.ID}, {saved.ID, uuid.New()}} {
		references, err = repository.RegenerationReferences(t.Context(), owner, ids)
		require.ErrorIs(t, err, segment.ErrNotFound)
		require.Nil(t, references)
	}
}
