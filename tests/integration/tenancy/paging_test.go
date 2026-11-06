//go:build integration

package tenancy_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMaintenancePagersFilterOwnerBeforeLimitingAndKeepGlobalMatchingSeparate(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	for sequence := 2; sequence <= 26; sequence++ {
		saveTenantActivity(t, fixture.client, fixture.left.reference.UserID, sequence)
		saveTenantActivity(t, fixture.client, fixture.right.reference.UserID, sequence)
	}
	repository := segments.New(fixture.client)
	for _, tenant := range []tenantActivity{fixture.left, fixture.right} {
		first, err := repository.ActivityPage(t.Context(), tenant.reference.UserID, uuid.Nil)
		require.NoError(t, err)
		require.Len(t, first, 25)
		last, err := repository.ActivityPage(t.Context(), tenant.reference.UserID, first[24].ID)
		require.NoError(t, err)
		require.Len(t, last, 1)
		for _, page := range [][]activity.Reference{first, last} {
			for _, reference := range page {
				require.Equal(t, tenant.reference.UserID, reference.UserID)
			}
			require.NoError(t, activities.NewRepository(fixture.client).CreateAchievementSummaries(t.Context(), page))
		}
	}
	after := uuid.Nil
	seen := map[uuid.UUID]int{}
	for {
		page, err := repository.GlobalActivityPage(t.Context(), after)
		require.NoError(t, err)
		for _, reference := range page {
			seen[reference.UserID]++
			after = reference.ID
		}
		if len(page) < 25 {
			break
		}
	}
	require.Equal(t, map[uuid.UUID]int{fixture.left.reference.UserID: 26, fixture.right.reference.UserID: 26}, seen)
}
