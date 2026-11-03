package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type manualUploads struct{ owner, id uuid.UUID }

func (service manualUploads) UploadActivity(_ context.Context,
	owner uuid.UUID,
	filename string,
	data []byte) (activity.Upload,
	error,
) {
	if owner != service.owner {
		return activity.Upload{}, auth.ErrAccessDenied
	}

	return activity.Upload{
			ID:        service.id,
			Filename:  filename,
			SizeBytes: int64(len(data)),
			CreatedAt: time.Now().UTC(),
			Status:    "queued",
		},
		nil
}

func (service manualUploads) History(_ context.Context,
	owner uuid.UUID, _ models.UploadListRequest,
) ([]activity.Upload, error) {
	if owner != service.owner {
		return nil, auth.ErrAccessDenied
	}

	return []activity.Upload{{ID: service.id, Filename: "ride.gpx", Status: "completed"}}, nil
}

func TestManualUploadReceiptAndFileHistory(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}
	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials,
			credentials),
		Uploads: manualUploads{
			owner: owner,
			id:    id,
		},
		Logger: slog.Default(),
	})
	request := httptest.NewRequestWithContext(t.Context(),
		http.MethodPost,
		"/api/uploads/activities?filename=ride.gpx",
		strings.NewReader("original"))
	request.Header.Set("Authorization", "Bearer fixture")
	request.Header.Set("Content-Type", "application/octet-stream")

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	require.Equal(t, http.StatusAccepted, response.Code)
	require.Contains(t, response.Body.String(), id.String())
	require.Contains(t, response.Body.String(), "queued")
	require.NotContains(t, response.Body.String(), "file://")
	request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/uploads/activities", nil)
	request.Header.Set("Authorization", "Bearer fixture")

	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Contains(t, response.Body.String(), "ride.gpx")
	require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
}

func TestInvalidUploadHistoryCursorIsRejectedBeforeService(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	credentials := authentication{owner: owner}
	server := api.NewServer(api.Options{
		Auth:   auth.NewService(credentials, credentials),
		Logger: slog.Default(),
	})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/uploads/activities?cursor=bad", nil)
	request.Header.Set("Authorization", "Bearer fixture")

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	require.Equal(t, http.StatusBadRequest, response.Code)
}
