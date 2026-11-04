package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/stretchr/testify/require"
)

func TestHeartRateProfileRequestsValidateCalendarDatesAndPageBounds(t *testing.T) {
	t.Parallel()

	_, err := (models.SaveHeartRateProfileRequest{Body: models.HeartRateProfile{EffectiveDate: "2026-02-30"}}).Prepare()
	require.ErrorIs(t, err, activity.ErrHeartRateProfile)
	request, err := (models.HeartRateProfilesRequest{}).Prepare()
	require.NoError(t, err)
	require.Equal(t, models.HeartRateProfilesRequest{Page: 1, Limit: 25}, request)
	_, err = (models.HeartRateProfilesRequest{Page: 10001}).Prepare()
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)
}
