//go:build integration

package activities_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/users"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/stretchr/testify/require"
)

// These are explicit fixture thresholds, not inferred athlete physiology.
func requireNativeZones(t *testing.T, client *ent.Client, reference activity.Reference) {
	t.Helper()
	require.NoError(t, users.NewRepository(client).SaveHeartRateProfile(t.Context(), reference.UserID,
		activity.HeartRateProfile{EffectiveAt: time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC), Ceilings: []int{120, 140, 160, 180}}))
	repository := activities.NewRepository(client)
	steps := ingestion.Activities{HeartRateZones: repository}
	require.NoError(t, steps.CreateHeartRateZones(t.Context(), reference))
	service := services.NewActivities(repository)
	request, err := (models.AnalysisRequest{SessionPage: 1, ID: reference.ID}).Prepare()
	require.NoError(t, err)
	result, err := service.Analysis(t.Context(), reference.UserID, request)
	require.NoError(t, err)
	require.Equal(t, "ready", result.Status.HeartRateZones)
	require.Len(t, result.HeartRateZones, 5)
	require.Positive(t, result.HeartRateZoneSummary.ClassifiedSeconds)
	var share float64
	for _, zone := range result.HeartRateZones {
		share += zone.SharePercent
	}
	require.InDelta(t, 100, share, 1e-9)
}
