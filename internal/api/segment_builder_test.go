package api_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type builderManager struct{ segmentManager }

func (service builderManager) Builder(ctx context.Context, owner uuid.UUID, request models.SegmentBuilderRequest) (models.SegmentBuilder, error) {
	saved, err := service.Get(ctx, owner, request.ID)

	return models.SegmentBuilder{ActivityID: saved.ID, RecordingID: saved.ID, SHA256: strings.Repeat("a", 64), Status: "ready", Page: request.Page, TotalParts: 1, Points: []segment.BuilderPoint{}}, err
}

func (service builderManager) CreateFromActivity(ctx context.Context, owner uuid.UUID, request models.CreateSegmentFromActivityRequest) (segment.SavedSegment, error) {
	if _, err := request.Prepare(); err != nil {
		return segment.SavedSegment{}, err
	}

	if request.Body.SHA256 == strings.Repeat("f", 64) {
		return segment.SavedSegment{}, segment.ErrBuilderChanged
	}

	return service.Get(ctx, owner, request.ID)
}

func TestBuilderEndpointsUseAuthenticationAndSavedSourceConflicts(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Segments: builderManager{segmentManager: segmentManager{owner: owner, id: id}}, Logger: slog.Default()})
	body, err := json.Marshal(models.SegmentCrop{Title: "Hill", RecordingID: id, SHA256: strings.Repeat("a", 64), FirstSample: 0, LastSample: 1})
	require.NoError(t, err)

	for _, scenario := range []struct {
		method, path, body, token string
		status                    int
	}{
		{"GET", "/segment-source", "", "fixture", http.StatusOK},
		{"GET", "/segment-source", "", "", http.StatusUnauthorized},
		{"POST", "/segments", string(body), "fixture", http.StatusCreated},
		{"POST", "/segments", strings.ReplaceAll(string(body), strings.Repeat("a", 64), strings.Repeat("f", 64)), "fixture", http.StatusConflict},
	} {
		request := httptest.NewRequestWithContext(t.Context(), scenario.method, "/api/activities/"+id.String()+scenario.path, strings.NewReader(scenario.body))
		request.Header.Set("Content-Type", "application/json")

		if scenario.token != "" {
			request.Header.Set("Authorization", "Bearer "+scenario.token)
		}

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, scenario.status, response.Code, response.Body.String())
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	}
}
