package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type adminAuthentication struct {
	authentication

	administrator, disabled bool
}

func (credentials adminAuthentication) Find(context.Context, auth.Identity) (auth.User, error) {
	return auth.User{PID: credentials.owner.String(), IsAdmin: credentials.administrator, Disabled: credentials.disabled}, nil
}

func adminServer(service handlers.AdminService, access string) *echo.Echo {
	credentials := adminAuthentication{
		owner: uuid.New(), administrator: access == "admin", disabled: access == "disabled",
	}

	return api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Admin: service})
}

func adminRequest(t *testing.T, server http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), method, "/api/admin"+path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	result := httptest.NewRecorder()
	server.ServeHTTP(result, request)

	return result
}
