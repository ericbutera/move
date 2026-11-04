//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDeletionRetryKeepsTheOwnedTombstone(t *testing.T) {
	fixture := newProviderActivity(t)
	owner, id := fixture.first.UserID, fixture.first.ID
	require.NoError(t, fixture.repository.Delete(t.Context(), owner, id))
	before := fixture.requireSelection(t, fixture.first)
	require.NotNil(t, before.DeletedAt)
	require.NoError(t, fixture.repository.Delete(t.Context(), owner, id))
	require.Equal(t, before.DeletedAt, fixture.requireSelection(t, fixture.first).DeletedAt)
	require.ErrorIs(t, fixture.repository.Delete(t.Context(), uuid.New(), id), activity.ErrNotFound)
	require.ErrorIs(t, fixture.repository.Delete(t.Context(), owner, uuid.New()), activity.ErrNotFound)
}
