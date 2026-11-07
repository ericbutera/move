package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type starService struct {
	handlers.SegmentService

	owner uuid.UUID
}

func (service *starService) SetStar(_ context.Context, owner uuid.UUID, request models.SegmentStarRequest) (models.SegmentStar, error) {
	service.owner = owner

	return models.SegmentStar{ID: request.ID, Starred: request.Body.Starred}, nil
}

func TestSegmentStarEndpointUsesAuthenticatedIdentity(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()

	credentials := authentication{owner: owner}

	service := &starService{}

	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Segments: service})

	for _, token := range []string{"", "fixture"} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPatch, "/api/segments/"+id.String()+"/star", strings.NewReader(`{"starred":true}`))
		request.Header.Set("Content-Type", "application/json")

		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)

		if token == "" {
			require.Equal(t, http.StatusUnauthorized, response.Code)

			continue
		}

		require.Equal(t, http.StatusOK, response.Code, response.Body.String())

		require.Equal(t, owner, service.owner)

		var result models.SegmentStar

		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))

		require.True(t, result.Starred)

		require.Equal(t, id, result.ID)
	}
}
