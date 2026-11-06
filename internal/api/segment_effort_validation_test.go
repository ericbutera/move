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

type effortQueryReader struct {
	services.SegmentViewRepository

	calls int
}

func (reader *effortQueryReader) Efforts(_ context.Context, _ uuid.UUID, request models.SegmentEffortsRequest) (models.SegmentEffortPage, error) {
	reader.calls++

	return models.SegmentEffortPage{Efforts: []segment.Attempt{}, Page: request.Page, PerPage: 25}, nil
}

func TestEffortRequestsValidateBeforeReadingSavedResults(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		query  string
		status int
	}{
		{"", http.StatusOK},
		{"sort=recent", http.StatusOK},
		{"sort=fastest", http.StatusOK},
		{"sort=awards", http.StatusOK},
		{"sort=overall", http.StatusOK},
		{"sort=invalid", http.StatusUnprocessableEntity},
		{"page=-1", http.StatusUnprocessableEntity},
		{"page=10001", http.StatusUnprocessableEntity},
		{"from=invalid", http.StatusUnprocessableEntity},
		{"sort=overall&from=2026-01-01T00:00:00Z", http.StatusBadRequest},
		{"from=2026-01-02T00:00:00Z&to=2026-01-01T00:00:00Z", http.StatusBadRequest},
	} {
		owner, id := uuid.New(), uuid.New()
		credentials := authentication{owner: owner}
		reader := &effortQueryReader{}
		server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Logger: slog.Default(), SegmentViews: services.NewSegmentViews(reader)})
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/segments/"+id.String()+"/efforts?"+scenario.query, nil)
		request.Header.Set("Authorization", "Bearer fixture")

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, scenario.status, response.Code, response.Body.String())

		if scenario.status == http.StatusOK {
			require.Equal(t, 1, reader.calls)
		} else {
			require.Zero(t, reader.calls)
		}
	}
}
