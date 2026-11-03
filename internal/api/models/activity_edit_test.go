package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/stretchr/testify/require"
)

func TestActivityEditsValidateClassificationAndPreserveExplicitClears(t *testing.T) {
	t.Parallel()

	for _, patch := range []models.ActivityPatch{
		{},
		{Title: new("  ")},
		{Sport: new(models.SportFilter("bogus"))},
		{ActivityType: new(activity.Type("bogus"))},
	} {
		_, err := (models.UpdateActivityRequest{Body: patch}).Prepare()
		require.Error(t, err)
	}

	result, err := (models.UpdateActivityRequest{Body: models.ActivityPatch{
		Title: new("  Evening ride  "), LocationName: new(" "), Description: new(""),
		Sport: new(models.SportFilter(activity.SportMountainBike)), ActivityType: new(activity.Race),
	}}).Prepare()
	require.NoError(t, err)
	require.Equal(t, "Evening ride", *result.Body.Title)
	require.Empty(t, *result.Body.LocationName)
	require.Empty(t, *result.Body.Description)
	require.Nil(t, result.Body.PrivateNotes)
}
