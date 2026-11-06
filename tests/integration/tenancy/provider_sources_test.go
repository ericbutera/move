//go:build integration

package tenancy_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/stretchr/testify/require"
)

func TestIdenticalProviderActivityIDsCannotReplaceOrDeleteAnotherTenantsSelection(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	leftSource, rightSource := fixture.left.source, fixture.right.source
	leftSource.SHA256, rightSource.SHA256 = strings.Repeat("b", 64), strings.Repeat("b", 64)
	leftSource.Source, leftSource.SourceID = "strava", "42"
	rightSource.Source, rightSource.SourceID = "strava", "42"
	left := publishTenantActivity(t, fixture.client, leftSource)
	right := publishTenantActivity(t, fixture.client, rightSource)
	require.NotEqual(t, left.reference.ID, right.reference.ID)
	repository := activities.NewRepository(fixture.client)
	before, err := repository.Detail(t.Context(), right.reference.UserID, right.reference.ID)
	require.NoError(t, err)
	require.NoError(t, repository.DeleteSource(t.Context(), left.reference.UserID, "strava", "42"))
	_, err = repository.Detail(t.Context(), left.reference.UserID, left.reference.ID)
	require.ErrorIs(t, err, activity.ErrNotFound)
	after, err := repository.Detail(t.Context(), right.reference.UserID, right.reference.ID)
	require.NoError(t, err)
	require.Equal(t, before, after)
}
