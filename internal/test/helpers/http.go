package helpers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/require"
)

func JSONRequest(tb testing.TB, method, path string, body io.Reader) *http.Request {
	tb.Helper()

	request := httptest.NewRequestWithContext(tb.Context(), method, path, body)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	return request
}

func AuthenticatedRequest(tb testing.TB, method, path string, body io.Reader) *http.Request {
	tb.Helper()
	request := JSONRequest(tb, method, path, body)
	request.Header.Set("Authorization", "Bearer "+fixtures.AccessToken)

	return request
}

func ServeRequest(server http.Handler, request *http.Request) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	return response
}

func DecodeJSON[T any](tb testing.TB, response *httptest.ResponseRecorder) T {
	tb.Helper()

	var payload T
	require.NoError(tb, json.Unmarshal(response.Body.Bytes(), &payload))

	return payload
}
