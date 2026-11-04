package api_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSegmentAPIServesPublishedStatisticsFromItsMockedService(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}
	statistics := &segment.Statistics{
		EffortCount: 53, TimedEffortCount: 51, BestSeconds: new(90.0),
		CalculatedAt: time.Date(2026, time.November, 4, 12, 0, 0, 0, time.UTC),
	}
	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials, credentials), Logger: slog.Default(),
		Segments: segmentManager{owner: owner, id: id, statistics: statistics},
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/segments/"+id.String(), nil)
	request.Header.Set("Authorization", "Bearer fixture")

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())

	var saved segment.SavedSegment
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &saved))
	require.Equal(t, statistics, saved.Statistics)
}
