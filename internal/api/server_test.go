package api_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func get(tb testing.TB, path string) *httptest.ResponseRecorder {
	tb.Helper()

	server := api.NewServer(api.Options{
		Logger: slog.New(slog.DiscardHandler), Readiness: func(context.Context) error { return nil },
		ServiceName: fixtures.ServiceOverride, Version: fixtures.Version,
	})
	response := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(tb.Context(), http.MethodGet, path, nil)
	server.ServeHTTP(response, request)

	return response
}

func TestHealthReturnsHealthy(t *testing.T) {
	response := get(t, "/api/health")
	require.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, `{"status":"healthy"}`, response.Body.String())
}

func TestReadinessReturnsReady(t *testing.T) {
	response := get(t, "/api/ready")
	require.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, `{"status":"ready"}`, response.Body.String())
}

func TestVersionReturnsConfiguredIdentity(t *testing.T) {
	response := get(t, "/api/version")
	require.Equal(t, http.StatusOK, response.Code)

	expected := fmt.Sprintf(`{"service":%q,"version":%q}`, fixtures.ServiceOverride, fixtures.Version)
	assert.JSONEq(t, expected, response.Body.String())
}
