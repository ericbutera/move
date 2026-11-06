//go:build integration

package tenancy_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/uploadhistory"
	"github.com/ericbutera/move/internal/storage/users"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSettingsWithIdenticalEffectiveDatesRemainOwnerScoped(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := users.NewRepository(fixture.client)
	effective := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	for index, tenant := range []tenantActivity{fixture.left, fixture.right} {
		require.NoError(t, repository.SaveHeartRateProfile(t.Context(), tenant.reference.UserID, activity.HeartRateProfile{EffectiveAt: effective, Ceilings: []int{110 + index, 130 + index, 150 + index, 170 + index}}))
	}
	_, err := repository.SetUnitSystem(t.Context(), fixture.left.reference.UserID, "metric")
	require.NoError(t, err)
	for index, tenant := range []tenantActivity{fixture.left, fixture.right} {
		profiles, readErr := repository.ListHeartRateProfiles(t.Context(), tenant.reference.UserID, models.HeartRateProfilesRequest{Page: 1, Limit: 25})
		require.NoError(t, readErr)
		require.Equal(t, 1, profiles.Total)
		require.Equal(t, 110+index, profiles.Items[0].CeilingsBPM[0])
		current, readErr := repository.Find(t.Context(), auth.Identity{Issuer: teststorage.Issuer, Subject: tenant.reference.UserID.String()})
		require.NoError(t, readErr)
		require.Equal(t, []string{"metric", "imperial"}[index], current.UnitSystem)
	}
}

func TestUploadReceiptsCannotBeMutatedOrLinkedAcrossOwners(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := uploadhistory.New(fixture.client)
	receipt := activity.Upload{ID: uuid.New(), Filename: "private.fit", SizeBytes: 42, Status: "queued", CreatedAt: time.Now().UTC()}
	require.NoError(t, repository.Create(t.Context(), fixture.left.reference.UserID, receipt))
	foreign := receipt
	foreign.ID = uuid.New()
	require.NoError(t, repository.Create(t.Context(), fixture.right.reference.UserID, foreign))
	require.NoError(t, repository.Update(t.Context(), activity.UploadOutcome{ID: receipt.ID, Owner: fixture.right.reference.UserID, Status: "failed"}))
	own, err := repository.FindPage(t.Context(), fixture.left.reference.UserID, models.UploadListRequest{Limit: 1})
	require.NoError(t, err)
	require.Len(t, own, 1)
	require.Equal(t, "queued", own[0].Status)
	require.NoError(t, repository.Update(t.Context(), activity.UploadOutcome{ID: receipt.ID, Owner: fixture.left.reference.UserID, Status: "completed", ActivityID: &fixture.right.reference.ID}))
	own, err = repository.FindPage(t.Context(), fixture.left.reference.UserID, models.UploadListRequest{Limit: 1})
	require.NoError(t, err)
	require.Nil(t, own[0].ActivityID)
	other, err := repository.FindPage(t.Context(), fixture.right.reference.UserID, models.UploadListRequest{Limit: 1})
	require.NoError(t, err)
	require.Len(t, other, 1)
	require.Equal(t, foreign.ID, other[0].ID)
	require.Equal(t, "queued", other[0].Status)
}
