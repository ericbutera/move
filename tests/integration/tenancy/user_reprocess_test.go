//go:build integration

package tenancy_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUserReprocessScopeFiltersOwnerDeletionAndNewImportsBeforePaging(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	for sequence := 2; sequence <= 26; sequence++ {
		saveTenantActivity(t, fixture.client, fixture.left.reference.UserID, sequence)
		saveTenantActivity(t, fixture.client, fixture.right.reference.UserID, sequence)
	}
	repository := activities.NewRepository(fixture.client)
	before := time.Now().UTC()
	scope := activity.UserReprocessScope{UserID: fixture.left.reference.UserID, Before: before}
	total, err := repository.UserReprocessCount(t.Context(), scope.UserID, before)
	require.NoError(t, err)
	require.Equal(t, 26, total)
	later := saveTenantActivity(t, fixture.client, scope.UserID, 27)
	require.True(t, fixture.client.Activity.GetX(t.Context(), later.reference.ID).CreatedAt.After(before))
	require.NoError(t, fixture.client.Activity.UpdateOneID(fixture.left.reference.ID).SetDeletedAt(before).Exec(t.Context()))
	first, err := repository.UserReprocessPage(t.Context(), scope, uuid.Nil)
	require.NoError(t, err)
	require.Len(t, first, 25)
	for _, reference := range first {
		require.Equal(t, scope.UserID, reference.UserID)
		require.NotEqual(t, later.reference.ID, reference.ID)
		require.NotEqual(t, fixture.left.reference.ID, reference.ID)
	}
	last, err := repository.UserReprocessPage(t.Context(), scope, first[24].ID)
	require.NoError(t, err)
	require.Empty(t, last)
	_, err = repository.UserReprocessCount(t.Context(), uuid.New(), before)
	require.ErrorIs(t, err, activity.ErrNotFound)
}
