//go:build integration

package tenancy_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/stretchr/testify/require"
)

func TestRecordingReadsAndStagesBindBothOwnerAndSourceIdentity(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := recordings.New(fixture.client)
	victim := fixture.left.reference
	forgedSource := fixture.left.source
	forgedSource.UserID = fixture.right.reference.UserID
	reads := map[string]func() error{
		"summary": func() error {
			_, _, err := repository.Summary(t.Context(), forgedSource, victim.RecordingID.String())
			return err
		},
		"full recording": func() error {
			_, _, err := repository.Read(t.Context(), forgedSource, victim.RecordingID.String())
			return err
		},
		"samples":           func() error { _, err := repository.Samples(t.Context(), forgedSource, victim, 0, 2); return err },
		"coordinate":        func() error { _, _, err := repository.FirstCoordinate(t.Context(), forgedSource, victim); return err },
		"chart publication": func() error { return repository.SaveViews(t.Context(), forgedSource, victim.RecordingID.String()) },
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) { require.ErrorIs(t, read(), activity.ErrInvalidReference) })
	}
	_, _, err := repository.DerivedInput(t.Context(), forgedSource.UserID, victim.RecordingID)
	require.Error(t, err)
	for _, tenant := range []tenantActivity{fixture.left, fixture.right} {
		loaded, reference, readErr := repository.Read(t.Context(), tenant.source, tenant.reference.RecordingID.String())
		require.NoError(t, readErr)
		require.Equal(t, tenant.reference, reference)
		require.Len(t, loaded.Samples, 4)
		parts, queryErr := repository.WithinBounds(t.Context(), reference.UserID, recordings.Bounds{West: -1, South: 39, East: 1, North: 41})
		require.NoError(t, queryErr)
		require.Len(t, parts, 1)
		require.Equal(t, reference.ID, parts[0].ActivityID)
	}
}
