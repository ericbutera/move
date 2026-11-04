package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type preferenceRepository struct {
	owner uuid.UUID
	saved string
}

func (repository *preferenceRepository) SetUnitSystem(_ context.Context, owner uuid.UUID, units string,
) (auth.User, error) {
	if owner != repository.owner {
		return auth.User{}, auth.ErrAccessDenied
	}

	repository.saved = units

	return auth.User{PID: owner.String(), UnitSystem: units}, nil
}

func TestDisplayPreferencesUseAuthenticatedOwnerAndSupportedUnits(t *testing.T) {
	t.Parallel()

	for _, units := range []string{"metric", "imperial", "mixed"} {
		t.Run(units, func(t *testing.T) {
			t.Parallel()

			response, repository := preferenceRequest(t, `{"unit_system":"`+units+`"}`, "fixture")
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))

			var profile models.Profile
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &profile))
			require.Equal(t, units, profile.UnitSystem)
			require.Equal(t, units, repository.saved)
		})
	}
}

func TestDisplayPreferencesRejectUnknownMissingAndUnauthenticatedUpdates(t *testing.T) {
	t.Parallel()

	cases := []struct {
		body, token string
		status      int
	}{
		{`{"unit_system":"nautical"}`, "fixture", http.StatusUnprocessableEntity},
		{`{}`, "fixture", http.StatusUnprocessableEntity},
		{`{"unit_system":"metric"}`, "", http.StatusUnauthorized},
	}
	for _, test := range cases {
		t.Run(test.body+test.token, func(t *testing.T) {
			t.Parallel()

			response, repository := preferenceRequest(t, test.body, test.token)
			require.Equal(t, test.status, response.Code, response.Body.String())
			require.Empty(t, repository.saved)
		})
	}
}

func preferenceRequest(t *testing.T, body, token string) (*httptest.ResponseRecorder, *preferenceRepository) {
	t.Helper()

	repository := &preferenceRepository{owner: uuid.New()}
	credentials := authentication{owner: repository.owner}
	server := api.NewServer(api.Options{
		Auth:        auth.NewService(credentials, credentials),
		Preferences: services.NewPreferences(repository),
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPatch,
		"/api/account/preferences", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	return response, repository
}
