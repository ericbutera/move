package api_test

import (
	"context"
	"encoding/json"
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
)

type authentication struct{ owner uuid.UUID }

func (service authentication) Verify(_ context.Context, token string) (auth.Identity, error) {
	if token != "fixture" {
		return auth.Identity{}, auth.ErrUnauthenticated
	}

	return auth.Identity{Subject: "fixture"}, nil
}

func (service authentication) Resolve(context.Context, auth.Identity) (auth.User, error) {
	return auth.User{PID: service.owner.String()}, nil
}

func (service authentication) Find(ctx context.Context, identity auth.Identity) (auth.User, error) {
	return service.Resolve(ctx, identity)
}

type reader struct {
	handlers.ActivityService

	owner, activityID uuid.UUID
}

func (storage reader) List(_ context.Context, owner uuid.UUID, request models.ActivityListRequest) (models.ActivityPage, error) {
	if owner != storage.owner {
		return models.ActivityPage{}, auth.ErrAccessDenied
	}

	return models.NewActivityPage(request, []activity.Saved{{ID: storage.activityID, Title: "Morning ride"}}, 1), nil
}

func (storage reader) Get(_ context.Context, owner, id uuid.UUID) (models.ActivityDetails, error) {
	if owner != storage.owner || id != storage.activityID {
		return models.ActivityDetails{}, activity.ErrNotFound
	}

	return models.ActivityDetails{ID: id, Title: "Morning ride"}, nil
}

func (storage reader) Route(ctx context.Context, owner, id uuid.UUID) (activity.Route, error) {
	if _, err := storage.Get(ctx, owner, id); err != nil {
		return activity.Route{}, err
	}

	return activity.Route{Parts: []activity.RoutePart{}}, nil
}

func TestOwnerScopedReads(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}

	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials,
			credentials),
		Activities: reader{
			owner:      owner,
			activityID: id,
		},
		Logger: slog.Default(),
	})
	for _, test := range []struct {
		path, token string
		status      int
	}{
		{path: "/api/activities", token: "fixture", status: http.StatusOK},
		{path: "/api/activities/" + id.String(), token: "fixture", status: http.StatusOK},
		{path: "/api/activities/" + uuid.NewString(), token: "fixture", status: http.StatusNotFound},
		{path: "/api/activities?page=0", token: "fixture", status: http.StatusUnprocessableEntity},
		{path: "/api/activities", status: http.StatusUnauthorized},
		{path: "/api/activities?sport=mountain_bike", token: "fixture", status: http.StatusOK},
		{path: "/api/activities?sport=bogus", token: "fixture", status: http.StatusUnprocessableEntity},
		{path: "/api/activities/" + id.String() + "/route", token: "fixture", status: http.StatusOK},
		{path: "/api/activities/" + id.String() + "/analysis", token: "fixture", status: http.StatusOK},
		{path: "/api/activities/" + uuid.NewString() + "/analysis", token: "fixture", status: http.StatusNotFound},
		{path: "/api/activities/" + uuid.NewString() + "/route", token: "fixture", status: http.StatusNotFound},
	} {
		t.Run(test.path+test.token, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, test.path, nil)
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}

			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)

			if response.Code != test.status {
				t.Fatalf("status %d: %s", response.Code, response.Body)
			}

			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("private response is cacheable")
			}

			if strings.Contains(response.Body.String(), "file://") {
				t.Fatal("storage URI leaked")
			}

			if test.status == http.StatusOK &&
				!strings.HasSuffix(test.path, "/analysis") &&
				!strings.HasSuffix(test.path,
					"/route") &&
				!strings.Contains(response.Body.String(),
					"Morning ride") {
				t.Fatal("saved title absent")
			}

			var body map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func (storage reader) Analysis(ctx context.Context, owner uuid.UUID, request models.AnalysisRequest,
) (models.ActivityAnalysis, error) {
	if _, err := storage.Get(ctx, owner, request.ID); err != nil {
		return models.ActivityAnalysis{}, err
	}

	return models.EmptyActivityAnalysis(request.ID), nil
}
