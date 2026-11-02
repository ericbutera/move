package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type archiveService struct {
	owner uuid.UUID
	read  bool
}

func (service *archiveService) UploadArchive(_ context.Context, owner uuid.UUID, filename string,
	provider activity.Provider, reader io.Reader,
) (uploads.ArchiveStatus, error) {
	if owner != service.owner {
		return uploads.ArchiveStatus{}, auth.ErrAccessDenied
	}

	data, err := io.ReadAll(reader)
	service.read = string(data) == "ZIP bytes" && filename == "history.zip" && provider == activity.ProviderGarmin

	return uploads.ArchiveStatus{ID: "archive", Provider: provider, Filename: filename, Status: "running"}, err
}

func (*archiveService) ArchiveStatus(context.Context, uuid.UUID, string) (uploads.ArchiveStatus, error) {
	return uploads.ArchiveStatus{}, activity.ErrNotFound
}

func (*archiveService) RetryArchive(context.Context, uuid.UUID, string) (uploads.ArchiveStatus, error) {
	return uploads.ArchiveStatus{}, activity.ErrNotFound
}

func TestArchiveBodyRemainsReadableInHandler(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	credentials := authentication{owner: owner}
	archives := &archiveService{owner: owner}
	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials, credentials), Archives: archives, Logger: slog.Default(),
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		"/api/uploads/archives?filename=history.zip&provider=garmin", strings.NewReader("ZIP bytes"))
	request.Header.Set("Authorization", "Bearer fixture")
	request.Header.Set("Content-Type", "application/octet-stream")

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	require.Equal(t, http.StatusAccepted, response.Code, response.Body.String())
	require.True(t, archives.read, "the framework must not consume or decode the ZIP before the streaming handler")
	require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
}
