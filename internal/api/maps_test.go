package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type mapService struct{ handlers.MapService }

func (mapService) Image(_ context.Context, _ uuid.UUID, _ models.ActivityImageRequest) ([]byte, error) {
	return []byte("\x89PNG\r\n\x1a\nfixture"), nil
}

func (mapService) Tile(_ context.Context, _ uuid.UUID, _ models.HeatmapTileRequest) ([]byte, error) {
	return []byte("\x89PNG\r\n\x1a\nfixture"), nil
}

func TestPrivateMapResponsesUseRawPNGAndRequireAuthentication(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	credentials := authentication{owner: owner}
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Maps: mapService{}})

	for _, path := range []string{
		"/api/activities/" + uuid.NewString() + "/map.png?theme=dark",
		"/api/maps/heatmap/tiles/0/0/0",
	} {
		for _, authenticated := range []bool{false, true} {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
			if authenticated {
				request.Header.Set("Authorization", "Bearer fixture")
			}

			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)

			if !authenticated {
				require.Equal(t, http.StatusUnauthorized, response.Code)

				continue
			}

			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			require.Equal(t, "image/png", response.Header().Get("Content-Type"))
			require.Equal(t, "private, no-store", response.Header().Get("Cache-Control"))
			require.Equal(t, []byte("\x89PNG\r\n\x1a\nfixture"), response.Body.Bytes())
		}
	}
}

func TestMapOpenAPIExposesBinaryImagesWithoutJSONOrBase64(t *testing.T) {
	t.Parallel()

	document := api.OpenAPIDocument()

	for _, path := range []string{"/activities/{id}/map.png", "/maps/heatmap/tiles/{z}/{x}/{y}"} {
		response := document.Paths[path].Get.Responses["200"]
		require.Contains(t, response.Content, "image/png")
		require.NotContains(t, response.Content, "application/json")
		require.Equal(t, "binary", response.Content["image/png"].Schema.Format)
	}
}
