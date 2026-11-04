//go:build integration

package users_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/users"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestDatedHeartRateProfilesAreOwnerScopedAndPreserveExplicitDisable(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := users.NewRepository(client)
	before, first, second := time.Unix(0, 0), time.Unix(86400, 0), time.Unix(172800, 0)
	require.NoError(t, repository.SaveHeartRateProfile(t.Context(), owner,
		activity.HeartRateProfile{EffectiveAt: first, Ceilings: []int{120, 140, 160, 180}}))
	require.NoError(t, repository.SaveHeartRateProfile(t.Context(), owner, activity.HeartRateProfile{EffectiveAt: second}))
	for _, test := range []struct {
		at   time.Time
		want []int
	}{
		{before, nil}, {first, []int{120, 140, 160, 180}}, {second, []int{}},
	} {
		selected, err := repository.HeartRateProfileAt(t.Context(), owner, &test.at)
		require.NoError(t, err)
		require.Equal(t, test.want, selected.Ceilings)
	}
	foreign, err := repository.HeartRateProfileAt(t.Context(), other, &first)
	require.NoError(t, err)
	require.True(t, foreign.EffectiveAt.IsZero())
	page, err := repository.ListHeartRateProfiles(t.Context(), owner, models.HeartRateProfilesRequest{Page: 2, Limit: 1})
	require.NoError(t, err)
	require.Equal(t, 2, page.Total)
	require.Equal(t, "1970-01-02", page.Items[0].EffectiveDate)
	require.NoError(t, repository.SaveHeartRateProfile(t.Context(), owner, activity.HeartRateProfile{EffectiveAt: first}))
	disabled, err := repository.HeartRateProfileAt(t.Context(), owner, &first)
	require.NoError(t, err)
	require.Empty(t, disabled.Ceilings)
}
