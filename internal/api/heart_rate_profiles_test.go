package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type heartRateRepository struct {
	owner uuid.UUID
	saved *activity.HeartRateProfile
}

func (repository *heartRateRepository) SaveHeartRateProfile(_ context.Context, owner uuid.UUID,
	profile activity.HeartRateProfile,
) error {
	if owner != repository.owner {
		return auth.ErrAccessDenied
	}

	repository.saved = &profile

	return nil
}

func (repository *heartRateRepository) ListHeartRateProfiles(_ context.Context, owner uuid.UUID,
	request models.HeartRateProfilesRequest,
) (models.HeartRateProfiles, error) {
	if owner != repository.owner {
		return models.HeartRateProfiles{}, auth.ErrAccessDenied
	}

	if request.Page != 1 || request.Limit != 25 {
		return models.HeartRateProfiles{}, activity.ErrHeartRateProfile
	}

	return models.HeartRateProfiles{Items: []models.HeartRateProfile{
		{EffectiveDate: "2020-01-01", CeilingsBPM: []int{120, 140, 160, 180}},
	}, Total: 1}, nil
}

func TestHeartRateSettingsUseAuthenticatedOwnerAndSaveAnExplicitDate(t *testing.T) {
	t.Parallel()
	response, repository := heartRateRequest(t, http.MethodPatch,
		`{"effective_date":"2020-01-01","ceilings_bpm":[120,140,160,180]}`, "fixture")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Equal(t, []int{120, 140, 160, 180}, repository.saved.Ceilings)
	require.Equal(t, "2020-01-01T00:00:00Z", repository.saved.EffectiveAt.Format("2006-01-02T15:04:05Z"))
	response, _ = heartRateRequest(t, http.MethodGet, "", "fixture")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	require.Contains(t, response.Body.String(), `"total":1`)
}

func TestHeartRateSettingsRejectInvalidBoundsAndAllowExplicitDisable(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		body, token string
		status      int
	}{
		{`{"effective_date":"2020-01-01","ceilings_bpm":[]}`, "fixture", http.StatusOK},
		{`{"effective_date":"2020-01-01","ceilings_bpm":[120,120,160,180]}`, "fixture", http.StatusBadRequest},
		{`{"effective_date":"2020-01-01","ceilings_bpm":[120]}`, "fixture", http.StatusBadRequest},
		{`{"effective_date":"bad-date","ceilings_bpm":[]}`, "fixture", http.StatusUnprocessableEntity},
		{`{"effective_date":"2020-01-01","ceilings_bpm":[]}`, "", http.StatusUnauthorized},
	} {
		t.Run(test.body+test.token, func(t *testing.T) {
			t.Parallel()
			response, repository := heartRateRequest(t, http.MethodPatch, test.body, test.token)
			require.Equal(t, test.status, response.Code, response.Body.String())
			require.Equal(t, test.status == http.StatusOK, repository.saved != nil)
		})
	}
}

func heartRateRequest(t *testing.T, method, body, token string) (*httptest.ResponseRecorder, *heartRateRepository) {
	t.Helper()

	repository := &heartRateRepository{owner: uuid.New()}
	credentials := authentication{owner: repository.owner}
	server := api.NewServer(api.Options{
		Auth:              auth.NewService(credentials, credentials),
		HeartRateProfiles: services.NewHeartRateProfiles(repository),
	})
	request := httptest.NewRequestWithContext(t.Context(), method,
		"/api/account/heart-rate-zones", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	return response, repository
}
