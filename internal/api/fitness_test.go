package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type fitnessService struct{ owner uuid.UUID }

func (service fitnessService) History(_ context.Context,
	owner uuid.UUID, _ models.FitnessRequest,
) (models.FitnessHistory, error) {
	if owner != service.owner {
		return models.FitnessHistory{}, auth.ErrAccessDenied
	}

	return models.FitnessHistory{Points: []fitness.Day{{
		Date:         "2026-11-01",
		TrainingLoad: 56.25,
	}}, FitnessWindowDays: 42, FatigueWindowDays: 7}, nil
}

func (service fitnessService) Rebuild(_ context.Context, owner uuid.UUID) error {
	if owner != service.owner {
		return auth.ErrAccessDenied
	}

	return nil
}

func TestFitnessUsesAuthenticatedOwnerAndReturnsSavedHistory(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	credentials := authentication{owner: owner}
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials,
		credentials), Fitness: fitnessService{owner: owner}})

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		path := "/api/fitness"
		if method == http.MethodPost {
			path += "/rebuild"
		}

		request := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		request.Header.Set("Authorization", "Bearer fixture")

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"))

		if method == http.MethodGet {
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			require.Contains(t, response.Body.String(), "56.25")
		} else {
			require.Equal(t, http.StatusAccepted, response.Code, response.Body.String())
		}
	}

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/fitness", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	require.Equal(t, http.StatusUnauthorized, response.Code)
}
