package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type segmentManager struct {
	handlers.SegmentService

	owner, id   uuid.UUID
	statistics  *segment.Statistics
	deleteError error
}

func (service segmentManager) Get(_ context.Context, owner, id uuid.UUID) (segment.SavedSegment, error) {
	if owner != service.owner || id != service.id {
		return segment.SavedSegment{}, segment.ErrNotFound
	}

	return segment.SavedSegment{
		ID: id, Title: "Connector", Mode: "xc", Format: "gpx",
		Statistics: service.statistics, ProcessingStatus: segment.ProcessingReady,
	}, nil
}

func (service segmentManager) List(ctx context.Context, owner uuid.UUID,
	_ models.SegmentListRequest,
) ([]segment.SavedSegment, error) {
	saved, err := service.Get(ctx, owner, service.id)

	return []segment.SavedSegment{saved}, err
}

func (service segmentManager) Upload(ctx context.Context, owner uuid.UUID,
	request models.SegmentUploadRequest,
) (segment.SavedSegment, error) {
	if request.Filename != "route.gpx" || string(request.RawBody) != "route bytes" {
		return segment.SavedSegment{}, segment.ErrInvalid
	}

	return service.Get(ctx, owner, service.id)
}

func (service segmentManager) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdateSegmentRequest,
) (segment.SavedSegment, error) {
	saved, err := service.Get(ctx, owner, request.ID)
	if request.Body.Title != nil {
		saved.Title = *request.Body.Title
	}

	return saved, err
}

func (service segmentManager) Rebuild(ctx context.Context, owner, id uuid.UUID) (segment.SavedSegment, error) {
	return service.Get(ctx, owner, id)
}

func (service segmentManager) Delete(ctx context.Context, owner, id uuid.UUID) error {
	if _, err := service.Get(ctx, owner, id); err != nil {
		return err
	}

	return service.deleteError
}

func TestAuthenticatedSegmentManagement(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}

	server := api.NewServer(api.Options{
		Auth:     auth.NewService(credentials, credentials),
		Segments: segmentManager{owner: owner, id: id}, Logger: slog.Default(),
	})
	for _, test := range []struct {
		method, path, body, token string
		status                    int
	}{
		{"GET", "/api/segments", "", "fixture", http.StatusOK},
		{"POST", "/api/segments/" + id.String() + "/rebuild", "", "fixture", http.StatusAccepted},
		{"POST", "/api/segments/" + id.String() + "/rebuild", "", "", http.StatusUnauthorized},
		{"POST", "/api/segments/" + uuid.NewString() + "/rebuild", "", "fixture", http.StatusNotFound},
		{"GET", "/api/segments", "", "", http.StatusUnauthorized},
		{"GET", "/api/segments?cursor=bad", "", "fixture", http.StatusBadRequest},
		{"GET", "/api/segments/" + id.String(), "", "fixture", http.StatusOK},
		{"GET", "/api/segments/" + uuid.NewString(), "", "fixture", http.StatusNotFound},
		{"POST", "/api/segments?filename=route.gpx", "route bytes", "fixture", http.StatusCreated},
		{"POST", "/api/segments?filename=route.gpx", "route bytes", "", http.StatusUnauthorized},
		{"PATCH", "/api/segments/" + id.String(), `{"title":" Renamed "}`, "fixture", http.StatusOK},
		{"PATCH", "/api/segments/" + id.String(), `{"starred":false}`, "fixture", http.StatusUnprocessableEntity},
		{"PATCH", "/api/segments/" + id.String(), `{"title":"Changed","mode":"dh"}`, "fixture", http.StatusUnprocessableEntity},
		{"PATCH", "/api/segments/" + id.String(), `{"title":" "}`, "fixture", http.StatusBadRequest},
		{"PATCH", "/api/segments/" + id.String(), `{}`, "fixture", http.StatusBadRequest},
		{"PATCH", "/api/segments/" + uuid.NewString(), `{"title":"Rename"}`, "fixture", http.StatusNotFound},
	} {
		t.Run(test.method+test.path+test.body+test.token, func(t *testing.T) {
			t.Parallel()
			request := httptest.NewRequestWithContext(t.Context(), test.method, test.path, strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")

			if test.method == http.MethodPost {
				request.Header.Set("Content-Type", "application/octet-stream")
			}

			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}

			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)
			require.Equal(t, test.status, response.Code, response.Body.String())
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
			require.NotContains(t, response.Body.String(), "source_uri")
			require.NotContains(t, response.Body.String(), "points")
		})
	}
}

func TestPublishedSegmentsHaveNoDestructiveHTTPOperations(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}

	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Segments: segmentManager{owner: owner, id: id}, Logger: slog.Default()})
	for _, operation := range []struct {
		method, path string
		status       int
	}{
		{http.MethodDelete, "/api/segments/" + id.String(), http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/segments/" + id.String() + "/route", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/segments/" + id.String() + "/builder-source", http.StatusNotFound},
	} {
		request := httptest.NewRequestWithContext(t.Context(), operation.method, operation.path, nil)
		request.Header.Set("Authorization", "Bearer fixture")

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, operation.status, response.Code, response.Body.String())
	}
}
