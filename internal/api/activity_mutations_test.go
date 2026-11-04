package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type activityWrites struct {
	handlers.ActivityJobService

	reader

	busy uuid.UUID
}

func (storage activityWrites) Update(_ context.Context, owner uuid.UUID, request models.UpdateActivityRequest,
) (models.ActivityDetails, error) {
	if request.ID == storage.busy && owner == storage.owner {
		return models.ActivityDetails{}, activity.ErrMutationInProgress
	}

	if owner != storage.owner || request.ID != storage.activityID {
		return models.ActivityDetails{}, activity.ErrNotFound
	}

	return models.ActivityDetails{ID: request.ID, Title: *request.Body.Title}, nil
}

func (storage activityWrites) Delete(_ context.Context, owner, id uuid.UUID) error {
	if id == storage.busy && owner == storage.owner {
		return activity.ErrMutationInProgress
	}

	if owner != storage.owner || id != storage.activityID {
		return activity.ErrNotFound
	}

	return nil
}

func TestActivityMutationsUseTheAuthenticatedOwnerAndNoStoreResponses(t *testing.T) {
	t.Parallel()

	owner, id, busy := uuid.New(), uuid.New(), uuid.New()
	credentials := authentication{owner: owner}

	server := api.NewServer(api.Options{
		Auth:         auth.NewService(credentials, credentials),
		ActivityJobs: activityWrites{reader: reader{owner: owner, activityID: id}, busy: busy}, Logger: slog.Default(),
	})

	for _, test := range []struct {
		method, id, body, token string
		status                  int
	}{
		{http.MethodPatch, id.String(), `{"title":"Edited ride"}`, "fixture", http.StatusOK},
		{http.MethodDelete, id.String(), "", "fixture", http.StatusNoContent},
		{http.MethodPatch, busy.String(), `{"title":"Edited ride"}`, "fixture", http.StatusConflict},
		{http.MethodDelete, busy.String(), "", "fixture", http.StatusConflict},
		{http.MethodDelete, uuid.NewString(), "", "fixture", http.StatusNotFound},
		{http.MethodPatch, id.String(), `{"title":" "}`, "fixture", http.StatusBadRequest},
		{http.MethodPatch, id.String(), `{"sport":"bogus"}`, "fixture", http.StatusUnprocessableEntity},
		{http.MethodDelete, id.String(), "", "", http.StatusUnauthorized},
	} {
		t.Run(test.method+test.id+test.body+test.token, func(t *testing.T) {
			t.Parallel()
			request := httptest.NewRequestWithContext(
				t.Context(), test.method, "/api/activities/"+test.id, strings.NewReader(test.body),
			)
			request.Header.Set("Content-Type", "application/json")

			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}

			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)
			require.Equal(t, test.status, response.Code, response.Body.String())
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))

			if test.status == http.StatusOK {
				require.Contains(t, response.Body.String(), "Edited ride")
			}
		})
	}
}
