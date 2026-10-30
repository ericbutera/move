package helpers

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/activity"
	entactivityimport "github.com/ericbutera/move/internal/storage/ent/activityimport"
	"github.com/ericbutera/move/internal/storage/ent/recordingsource"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/require"
)

func ImportOwner(tb testing.TB, client *ent.Client, seed uint64) *ent.User {
	tb.Helper()

	fixture := fixtures.New(seed).User()
	owner, err := client.User.Create().SetPid(fixture.Pid).
		SetOidcIssuer(fixture.OidcIssuer).SetOidcSubject(fixture.OidcSubject).
		SetEmail(fixture.Email).SetName(fixture.Name).Save(tb.Context())
	require.NoError(tb, err)
	tb.Cleanup(func() {
		ctx := context.WithoutCancel(tb.Context())
		_, err = client.ActivityImport.Delete().Where(entactivityimport.OwnerPidEQ(owner.Pid)).Exec(ctx)
		require.NoError(tb, err)
		_, err = client.Activity.Delete().Where(activity.OwnerPidEQ(owner.Pid)).Exec(ctx)
		require.NoError(tb, err)
		_, err = client.RecordingSource.Delete().Where(recordingsource.OwnerPidEQ(owner.Pid)).Exec(ctx)
		require.NoError(tb, err)
		_, err = client.User.Delete().Where(user.PidEQ(owner.Pid)).Exec(ctx)
		require.NoError(tb, err)
	})

	return owner
}
