//go:build integration

package tenancy_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestPrivateActivityReadsRejectAnotherPopulatedTenant(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := activities.NewRepository(fixture.client)
	service := services.NewActivities(repository)
	reference := fixture.left.reference
	reads := map[string]func(uuid.UUID) error{
		"detail": func(owner uuid.UUID) error { _, err := repository.Detail(t.Context(), owner, reference.ID); return err },
		"selection": func(owner uuid.UUID) error {
			_, err := repository.SelectedRecording(t.Context(), owner, reference.ID)
			return err
		},
		"original": func(owner uuid.UUID) error {
			_, err := repository.ReplacementSource(t.Context(), owner, reference.ID)
			return err
		},
		"route": func(owner uuid.UUID) error { _, err := service.Route(t.Context(), owner, reference.ID); return err },
		"map":   func(owner uuid.UUID) error { _, err := repository.Map(t.Context(), owner, reference.ID); return err },
		"analysis": func(owner uuid.UUID) error {
			_, err := repository.Analysis(t.Context(), owner, models.AnalysisRequest{ID: reference.ID, SessionPage: 1, ClimbPage: 1, EffortPage: 1, LapPage: 1}, reference.RecordingID)
			return err
		},
		"segments": func(owner uuid.UUID) error {
			_, err := repository.SegmentGroups(t.Context(), owner, models.ActivitySegmentsRequest{ID: reference.ID, Page: 1}, reference.RecordingID)
			return err
		},
		"runs": func(owner uuid.UUID) error {
			_, err := repository.SegmentRuns(t.Context(), owner, models.ActivitySegmentRunsRequest{ActivitySegmentsRequest: models.ActivitySegmentsRequest{ID: reference.ID, Page: 1}, SegmentID: uuid.New()}, reference.RecordingID)
			return err
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, read(reference.UserID))
			require.ErrorIs(t, read(fixture.right.reference.UserID), activity.ErrNotFound)
		})
	}
}

func TestForeignMutationsAndQueuedReferencesPreserveTheVictim(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := activities.NewRepository(fixture.client)
	victim := fixture.left.reference
	before, err := repository.Detail(t.Context(), victim.UserID, victim.ID)
	require.NoError(t, err)
	_, err = repository.Update(t.Context(), fixture.right.reference.UserID, models.UpdateActivityRequest{ID: victim.ID, Body: models.ActivityPatch{PrivateNotes: new("foreign notes"), Title: new("foreign title")}})
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.ErrorIs(t, repository.Delete(t.Context(), fixture.right.reference.UserID, victim.ID), activity.ErrNotFound)
	jobs := services.NewActivityJobs(repository, nil)
	require.ErrorIs(t, jobs.Rebuild(t.Context(), fixture.right.reference.UserID, victim.ID), activity.ErrNotFound)
	require.ErrorIs(t, jobs.Reprocess(t.Context(), fixture.right.reference.UserID, victim.ID), activity.ErrNotFound)
	forged := victim
	forged.UserID = fixture.right.reference.UserID
	require.NoError(t, repository.Resolve(t.Context(), forged, "foreign location", "test"))
	require.NoError(t, repository.CreateAchievementSummaries(t.Context(), []activity.Reference{forged}))
	require.NoError(t, repository.CreateMatchingSummaries(t.Context(), []activity.Reference{forged}))
	after, err := repository.Detail(t.Context(), victim.UserID, victim.ID)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.ErrorIs(t, repository.CreateAchievementSummaries(t.Context(), []activity.Reference{victim, fixture.right.reference}), activity.ErrInvalidReference)
	require.ErrorIs(t, repository.CreateMatchingSummaries(t.Context(), []activity.Reference{victim, fixture.right.reference}), activity.ErrInvalidReference)
}

func TestActivityListsAndPinnedRecordingsCannotCrossTenants(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	require.NotEqual(t, fixture.left.reference.ID, fixture.right.reference.ID)
	require.NotEqual(t, fixture.left.reference.RecordingID, fixture.right.reference.RecordingID)
	repository := activities.NewRepository(fixture.client)
	for _, tenant := range []tenantActivity{fixture.left, fixture.right} {
		page, err := repository.FindPage(t.Context(), tenant.reference.UserID, models.ActivityListRequest{Page: 1, PerPage: 1})
		require.NoError(t, err)
		require.Len(t, page, 1)
		require.Equal(t, tenant.reference.ID, page[0].ID)
	}
	_, err := repository.Analysis(t.Context(), fixture.left.reference.UserID, models.AnalysisRequest{ID: fixture.left.reference.ID, SessionPage: 1, ClimbPage: 1, EffortPage: 1, LapPage: 1}, fixture.right.reference.RecordingID)
	require.Error(t, err)
}
