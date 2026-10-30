package api_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Verify Move's owner/transport handoff, without testing the library's tus protocol.
func TestUploadDelegatesOriginalRequestToOwnerHandler(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	source := setup.Fixture.Recording.Source

	var (
		forwarded *http.Request
		chunk     []byte
		readErr   error
	)

	protocol := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		forwarded = request
		chunk, readErr = io.ReadAll(request.Body)

		response.Header().Set("Upload-Offset", "9")
		response.WriteHeader(http.StatusNoContent)
	})
	setup.Service.On("Handler", source.OwnerID).Return(protocol).Once()

	request := helpers.AuthenticatedRequest(t, http.MethodPatch, uploads.BasePath+source.ID.String(), strings.NewReader("chunk"))
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Tus-Resumable", "1.0.0")
	request.Header.Set("Upload-Offset", "4")
	response := helpers.ServeRequest(setup.Server(t), request)

	require.NotNil(t, forwarded)
	require.NoError(t, readErr)
	assert.Equal(t, "chunk", string(chunk))
	assert.Equal(t, "1.0.0", forwarded.Header.Get("Tus-Resumable"))
	assert.Equal(t, "4", forwarded.Header.Get("Upload-Offset"))
	assert.Equal(t, http.StatusNoContent, response.Code)
	assert.Equal(t, "9", response.Header().Get("Upload-Offset"))
}
