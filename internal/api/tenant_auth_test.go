package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type tenantCredentials map[string]auth.User

func (credentials tenantCredentials) Verify(_ context.Context, token string) (auth.Identity, error) {
	if _, exists := credentials[token]; !exists {
		return auth.Identity{}, auth.ErrUnauthenticated
	}

	return auth.Identity{Issuer: "https://tenants.example.invalid", Subject: token}, nil
}

func (credentials tenantCredentials) Resolve(_ context.Context, identity auth.Identity) (auth.User, error) {
	user, exists := credentials[identity.Subject]
	if !exists {
		return auth.User{}, auth.ErrUnauthenticated
	}

	return user, nil
}

func (credentials tenantCredentials) Find(ctx context.Context, identity auth.Identity) (auth.User, error) {
	return credentials.Resolve(ctx, identity)
}

func TestEveryBrowserOperationRequiresAnEnabledAuthenticatedIdentity(t *testing.T) {
	t.Parallel()

	credentials := tenantCredentials{"disabled": {PID: uuid.NewString(), Disabled: true}}
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials)})

	for path, item := range api.OpenAPIDocument().Paths {
		for method, operation := range browserOperations(item) {
			if operation == nil || (method == http.MethodGet && (path == "/health" || path == "/ready" || path == "/version")) {
				continue
			}

			t.Run(method+path, func(t *testing.T) {
				t.Parallel()

				require.Equal(t, []map[string][]string{{"bearer": {}}}, operation.Security)

				for _, token := range []string{"", "unknown", "disabled"} {
					request := httptest.NewRequestWithContext(t.Context(), method, "/api"+tenantRequestPath(path), nil)
					if token != "" {
						request.Header.Set("Authorization", "Bearer "+token)
					}

					response := httptest.NewRecorder()
					server.ServeHTTP(response, request)

					status := http.StatusUnauthorized
					if token == "disabled" {
						status = http.StatusForbidden
					}

					require.Equal(t, status, response.Code, response.Body.String())
				}
			})
		}
	}
}

func browserOperations(item *huma.PathItem) map[string]*huma.Operation {
	return map[string]*huma.Operation{http.MethodGet: item.Get, http.MethodPost: item.Post, http.MethodPatch: item.Patch, http.MethodPut: item.Put, http.MethodDelete: item.Delete, http.MethodHead: item.Head, http.MethodOptions: item.Options}
}

func tenantRequestPath(path string) string {
	for _, name := range []string{"id", "user_id", "segment_id", "climb_id", "effort_id"} {
		path = strings.ReplaceAll(path, "{"+name+"}", uuid.NewString())
	}

	for _, name := range []string{"z", "x", "y"} {
		path = strings.ReplaceAll(path, "{"+name+"}", "0")
	}

	return path
}

func TestPrivateReadUsesVerifiedIdentityInsteadOfTenantHintsOrPreviousRequest(t *testing.T) {
	t.Parallel()

	owner, other, id := uuid.New(), uuid.New(), uuid.New()
	credentials := tenantCredentials{"owner": {PID: owner.String()}, "other": {PID: other.String()}}

	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Activities: reader{owner: owner, activityID: id}})
	for _, sample := range []struct {
		bearer, forwarded string
		status            int
	}{
		{"owner", "", http.StatusOK},
		{"other", "owner", http.StatusNotFound},
		{"", "owner", http.StatusOK},
		{"unknown", "owner", http.StatusUnauthorized},
		{"other", "", http.StatusNotFound},
		{"owner", "other", http.StatusOK},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/activities/"+id.String()+"?user_pid="+owner.String(), nil)
		if sample.bearer != "" {
			request.Header.Set("Authorization", "Bearer "+sample.bearer)
		}

		request.Header.Set("X-Forwarded-Access-Token", sample.forwarded)
		request.Header.Set("X-Auth-Request-User", owner.String())

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, sample.status, response.Code, response.Body.String())
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	}
}
