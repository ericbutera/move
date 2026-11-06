package uploads_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const transferPath = "/api" + uploads.ArchiveUploadPath

type archiveImporter struct {
	calls int
	data  []byte
	err   error
}

func (importer *archiveImporter) UploadArchive(_ context.Context, _ uuid.UUID, _ string,
	_ activity.Provider, reader io.Reader,
) (models.ArchiveStatus, error) {
	importer.calls++

	data, err := io.ReadAll(reader)
	if err != nil {
		return models.ArchiveStatus{}, err
	}

	importer.data = data

	return models.ArchiveStatus{ID: "saved-import"}, importer.err
}

func createTransfer(t *testing.T, server *uploads.Resumable, owner uuid.UUID, size int) string {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, transferPath+"/", nil)
	request.Header.Set("Upload-Length", strconv.Itoa(size))
	request.Header.Set("Upload-Metadata", "filename "+base64.StdEncoding.EncodeToString([]byte("history.zip"))+
		",provider "+base64.StdEncoding.EncodeToString([]byte("garmin")))
	response := serveTransfer(t, server, owner, request)
	require.Equal(t, http.StatusCreated, response.Code, response.Body.String())
	location := response.Header().Get("Location")
	require.Contains(t, location, transferPath+"/")

	return location
}

func serveTransfer(t *testing.T, server *uploads.Resumable, owner uuid.UUID,
	request *http.Request,
) *httptest.ResponseRecorder {
	t.Helper()
	request.Header.Set("Tus-Resumable", "1.0.0")

	response := httptest.NewRecorder()
	server.Serve(owner, response, request)

	return response
}

type interruptedBody struct{}

func (interruptedBody) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestTusUploadResumesAcrossAPIInstancesAndRejectsWrongOffset(t *testing.T) {
	t.Parallel()
	directory, importer, owner := t.TempDir(), &archiveImporter{}, uuid.New()
	server, err := uploads.NewResumable(directory, transferPath+"/", importer)
	require.NoError(t, err)
	location := createTransfer(t, server, owner, 8)
	partial := io.MultiReader(bytes.NewBufferString("abc"), interruptedBody{})
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPatch, location, partial)
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Upload-Offset", "0")
	require.GreaterOrEqual(t, serveTransfer(t, server, owner, request).Code, 400)
	server, err = uploads.NewResumable(directory, transferPath+"/", importer)
	require.NoError(t, err)
	request = httptest.NewRequestWithContext(t.Context(), http.MethodHead, location, nil)
	response := serveTransfer(t, server, owner, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "3", response.Header().Get("Upload-Offset"))
	request = httptest.NewRequestWithContext(t.Context(), http.MethodPatch, location, bytes.NewBufferString("xxxxx"))
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Upload-Offset", "0")
	require.Equal(t, http.StatusConflict, serveTransfer(t, server, owner, request).Code)

	id := location[len(transferPath)+1:]
	_, err = server.Complete(t.Context(), owner, id)
	require.ErrorIs(t, err, uploads.ErrUploadIncomplete)
	require.Zero(t, importer.calls)
	request = httptest.NewRequestWithContext(t.Context(), http.MethodPatch, location, bytes.NewBufferString("defgh"))
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Upload-Offset", "3")
	require.Equal(t, http.StatusNoContent, serveTransfer(t, server, owner, request).Code)
	result, err := server.Complete(t.Context(), owner, id)
	require.NoError(t, err)
	require.Equal(t, "saved-import", result.ID)
	require.Equal(t, []byte("abcdefgh"), importer.data)
}

func TestTusCompletionFailureRetainsUploadForRetryAndCleanupPreservesOriginal(t *testing.T) {
	t.Parallel()

	importer, owner := &archiveImporter{err: io.ErrUnexpectedEOF}, uuid.New()
	server, err := uploads.NewResumable(t.TempDir(), transferPath+"/", importer)
	require.NoError(t, err)
	location := createTransfer(t, server, owner, 4)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPatch, location, bytes.NewBufferString("data"))
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Upload-Offset", "0")
	require.Equal(t, http.StatusNoContent, serveTransfer(t, server, owner, request).Code)

	id := location[len(transferPath)+1:]
	_, err = server.Complete(t.Context(), owner, id)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	request = httptest.NewRequestWithContext(t.Context(), http.MethodHead, location, nil)
	require.Equal(t, "4", serveTransfer(t, server, owner, request).Header().Get("Upload-Offset"))

	importer.err = nil
	_, err = server.Complete(t.Context(), owner, id)
	require.NoError(t, err)
	require.Equal(t, 2, importer.calls)
	request = httptest.NewRequestWithContext(t.Context(), http.MethodDelete, location, nil)
	require.Equal(t, http.StatusNoContent, serveTransfer(t, server, owner, request).Code)
	require.Equal(t, []byte("data"), importer.data, "cleanup only removes partial-transfer storage")
	request = httptest.NewRequestWithContext(t.Context(), http.MethodHead, location, nil)
	require.Equal(t, http.StatusNotFound, serveTransfer(t, server, owner, request).Code)
}

func TestTusTransfersAreOwnerScoped(t *testing.T) {
	t.Parallel()

	importer := &archiveImporter{}
	server, err := uploads.NewResumable(t.TempDir(), transferPath+"/", importer)
	require.NoError(t, err)

	owner := uuid.New()

	location := createTransfer(t, server, owner, 8)
	for _, method := range []string{http.MethodHead, http.MethodPatch, http.MethodDelete} {
		request := httptest.NewRequestWithContext(t.Context(), method, location, nil)
		require.Equal(t, http.StatusNotFound, serveTransfer(t, server, uuid.New(), request).Code)
	}

	_, err = server.Complete(t.Context(), uuid.New(), location[len(transferPath)+1:])
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.Zero(t, importer.calls)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodHead, location, nil)
	response := serveTransfer(t, server, owner, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "0", response.Header().Get("Upload-Offset"))
	request = httptest.NewRequestWithContext(t.Context(), http.MethodPatch, location, bytes.NewBufferString("original"))
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Upload-Offset", "0")
	require.Equal(t, http.StatusNoContent, serveTransfer(t, server, owner, request).Code)
	_, err = server.Complete(t.Context(), owner, location[len(transferPath)+1:])
	require.NoError(t, err)
	require.Equal(t, []byte("original"), importer.data)
	require.Equal(t, 1, importer.calls)
}
