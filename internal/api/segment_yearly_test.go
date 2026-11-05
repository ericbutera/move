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

type yearlyReader struct {
	services.SegmentViewRepository

	owner uuid.UUID
}

func (reader yearlyReader) YearlyBests(_ context.Context, owner uuid.UUID, request models.SegmentYearlyRequest) (models.SegmentYearlyPage, error) {
	if owner != reader.owner {
		return models.SegmentYearlyPage{}, segment.ErrNotFound
	}

	return models.SegmentYearlyPage{Years: []segment.YearlyBest{}, Page: request.Page, PerPage: 25}, nil
}

func TestYearlyBestsAPIReadsAuthorizedSavedPage(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	credentials := authentication{owner: owner}
	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials, credentials), Logger: slog.Default(),
		SegmentViews: services.NewSegmentViews(yearlyReader{owner: owner}),
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
		"/api/segments/"+uuid.NewString()+"/yearly-bests?page=2", nil)
	request.Header.Set("Authorization", "Bearer fixture")

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"page":2`)
	require.Contains(t, response.Body.String(), `"years":[]`)
	require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
}
