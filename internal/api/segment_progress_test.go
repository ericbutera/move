package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type progressReader struct {
	services.SegmentViewRepository

	owner uuid.UUID
}

func (reader progressReader) Progress(_ context.Context, owner uuid.UUID, request models.SegmentProgressRequest) (models.SegmentProgressPage, error) {
	if owner != reader.owner {
		return models.SegmentProgressPage{}, segment.ErrNotFound
	}

	window := request.Window()

	return models.SegmentProgressPage{
		Points: []models.SegmentProgressPoint{}, Range: request.Range,
		Grain: window.Grain, From: window.FromDate, Through: window.ThroughDate, Page: request.Page, PerPage: 25,
	}, nil
}

func TestSegmentProgressAPIReadsTheAuthorizedPreparedCalendarRange(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	credentials := authentication{owner: owner}
	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials, credentials), Logger: slog.Default(),
		SegmentViews: services.NewSegmentViews(progressReader{owner: owner}),
	})

	for _, test := range []struct {
		query  string
		status int
	}{
		{"range=month&date=2026-11-08&page=2", http.StatusOK},
		{"range=year&date=2026-11-08", http.StatusOK},
		{"range=unknown", http.StatusUnprocessableEntity},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/segments/"+uuid.NewString()+"/progress?"+test.query, nil)
		request.Header.Set("Authorization", "Bearer fixture")

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, test.status, response.Code, response.Body.String())

		if test.status == http.StatusOK {
			require.Contains(t, response.Body.String(), `"points":[]`)
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
		}
	}
}
