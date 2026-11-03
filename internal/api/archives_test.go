package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type archiveTransfers struct {
	owner  uuid.UUID
	called bool
}

func (service *archiveTransfers) Serve(owner uuid.UUID, writer http.ResponseWriter, _ *http.Request) {
	service.called = owner == service.owner

	writer.WriteHeader(http.StatusNoContent)
}

func (*archiveTransfers) Complete(context.Context, uuid.UUID, string) (models.ArchiveStatus, error) {
	return models.ArchiveStatus{ID: "queued"}, nil
}

func TestTusRoutesUseExistingAuthenticationAndOwnerResolution(t *testing.T) {
	t.Parallel()

	for _, token := range []string{"", "fixture"} {
		t.Run("token "+token, func(t *testing.T) {
			t.Parallel()

			owner := uuid.New()
			credentials := authentication{owner: owner}
			transfers := &archiveTransfers{owner: owner}
			server := api.NewServer(api.Options{
				Auth:             auth.NewService(credentials, credentials),
				ArchiveTransfers: transfers, Logger: slog.Default(),
			})

			request := httptest.NewRequestWithContext(t.Context(), http.MethodHead,
				"/api"+uploads.ArchiveUploadPath+"/id", nil)
			if token != "" {
				request.Header.Set("Authorization", "Bearer "+token)
			}

			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)

			if token == "" {
				require.Equal(t, http.StatusUnauthorized, response.Code)
				require.False(t, transfers.called)
			} else {
				require.Equal(t, http.StatusNoContent, response.Code)
				require.True(t, transfers.called)
			}

			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
		})
	}
}
