package api_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthReturnsHealthy(t *testing.T) {
	request := helpers.JSONRequest(t, http.MethodGet, "/api/health", nil)
	response := helpers.ServeRequest(helpers.ReadyAPIServer(), request)
	require.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, `{"status":"healthy"}`, response.Body.String())
}

func TestReadinessReturnsReady(t *testing.T) {
	request := helpers.JSONRequest(t, http.MethodGet, "/api/ready", nil)
	response := helpers.ServeRequest(helpers.ReadyAPIServer(), request)
	require.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, `{"status":"ready"}`, response.Body.String())
}

func TestVersionReturnsConfiguredIdentity(t *testing.T) {
	request := helpers.JSONRequest(t, http.MethodGet, "/api/version", nil)
	response := helpers.ServeRequest(helpers.ReadyAPIServer(), request)
	require.Equal(t, http.StatusOK, response.Code)

	expected := fmt.Sprintf(`{"service":%q,"version":%q}`, fixtures.ServiceOverride, fixtures.Version)
	assert.JSONEq(t, expected, response.Body.String())
}
