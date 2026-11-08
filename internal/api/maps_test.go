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
	"github.com/ericbutera/move/internal/heatmap"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type mapService struct {
	handlers.MapService

	emphasis *int
	palette  *heatmap.Palette
}

func (mapService) Image(_ context.Context, _ uuid.UUID, _ models.ActivityImageRequest) ([]byte, error) {
	return []byte("\x89PNG\r\n\x1a\nfixture"), nil
}

func (service mapService) Tile(_ context.Context, _ uuid.UUID, request models.HeatmapTileRequest) ([]byte, error) {
	if service.emphasis != nil {
		*service.emphasis = request.Emphasis
	}

	if service.palette != nil {
		*service.palette = request.Palette
	}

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

func TestMapTileEmphasisDefaultsAndValidatesTheSliderRange(t *testing.T) {
	t.Parallel()

	credentials := authentication{owner: uuid.New()}
	emphasis := 999
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Maps: mapService{emphasis: &emphasis}})

	for _, sample := range []struct {
		query    string
		expected int
		status   int
	}{
		{"", 100, http.StatusOK},
		{"?emphasis=0", 0, http.StatusOK},
		{"?emphasis=-100", -100, http.StatusOK},
		{"?emphasis=50", 50, http.StatusOK},
		{"?emphasis=101", 50, http.StatusUnprocessableEntity},
		{"?emphasis=-101", 50, http.StatusUnprocessableEntity},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/maps/heatmap/tiles/0/0/0"+sample.query, nil)
		request.Header.Set("Authorization", "Bearer fixture")

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, sample.status, response.Code, response.Body.String())
		require.Equal(t, sample.expected, emphasis)
	}
}

func TestMapTilePaletteDefaultsAndValidatesBeforeRendering(t *testing.T) {
	t.Parallel()

	credentials := authentication{owner: uuid.New()}
	palette := heatmap.Palette("")
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Maps: mapService{palette: &palette}})

	for _, sample := range []struct {
		query    string
		expected heatmap.Palette
		status   int
	}{
		{"", heatmap.PaletteBlue, http.StatusOK},
		{"?palette=red-heat", heatmap.PaletteRedHeat, http.StatusOK},
		{"?palette=blue", heatmap.PaletteBlue, http.StatusOK},
		{"?palette=invented", heatmap.PaletteBlue, http.StatusUnprocessableEntity},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/maps/heatmap/tiles/0/0/0"+sample.query, nil)
		request.Header.Set("Authorization", "Bearer fixture")

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, sample.status, response.Code, response.Body.String())
		require.Equal(t, sample.expected, palette)
	}
}
