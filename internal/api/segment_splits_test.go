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
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type splitReader struct{ services.SegmentViewRepository }

func (splitReader) Splits(_ context.Context, _ uuid.UUID, request models.SegmentSplitsRequest) (models.SegmentSplits, error) {
	return models.SegmentSplits{
		SplitCount: request.Count, Status: models.SplitEmpty,
		SelectedStatus: models.SplitUnavailable, Sections: []models.SegmentSplitSection{},
	}, nil
}

func TestSplitAPIExposesSavedIndependentAvailability(t *testing.T) {
	t.Parallel()

	credentials := authentication{owner: uuid.New()}
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Logger: slog.Default(), SegmentViews: services.NewSegmentViews(splitReader{})})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/segments/"+uuid.NewString()+"/splits?split_count=20", nil)
	request.Header.Set("Authorization", "Bearer fixture")

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"split_count":20`)
	require.Contains(t, response.Body.String(), `"selected_status":"unavailable"`)
	require.Contains(t, response.Body.String(), `"selected":null`)
	require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
}
