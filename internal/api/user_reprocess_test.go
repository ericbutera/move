package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type userReprocessAPI struct {
	actor, owner uuid.UUID
	calls        int
}

func (service *userReprocessAPI) Start(_ context.Context, actor uuid.UUID, request models.UserReprocessRequest) error {
	service.actor, service.owner = actor, request.UserID
	service.calls++

	return nil
}

func (service *userReprocessAPI) Status(_ context.Context, request models.UserReprocessRequest) (models.UserReprocessStatus, error) {
	service.owner = request.UserID
	service.calls++

	return models.UserReprocessStatus{Status: "running"}, nil
}

func TestUserReprocessingRequiresServerOwnedAdminRoleAndKeepsTargetSeparate(t *testing.T) {
	t.Parallel()

	admin, target := uuid.New(), uuid.New()
	credentials := tenantCredentials{"admin": {PID: admin.String(), IsAdmin: true}, "rider": {PID: target.String()}, "disabled-admin": {PID: admin.String(), IsAdmin: true, Disabled: true}}

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for token, expected := range map[string]int{"": 401, "rider": 403, "disabled-admin": 403, "admin": 200} {
			t.Run(method+token, func(t *testing.T) {
				t.Parallel()

				service := &userReprocessAPI{}
				server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), UserReprocess: service})

				request := httptest.NewRequestWithContext(t.Context(), method, "/api/admin/users/"+target.String()+"/activities/reprocess", nil)
				if token != "" {
					request.Header.Set("Authorization", "Bearer "+token)
				}

				request.Header.Set("X-Auth-Request-User", admin.String())
				request.Header.Set("X-Admin", "true")

				response := httptest.NewRecorder()
				server.ServeHTTP(response, request)

				if token == "admin" && method == http.MethodPost {
					expected = http.StatusAccepted
				}

				require.Equal(t, expected, response.Code, response.Body.String())

				if token == "admin" {
					require.Equal(t, target, service.owner)
					require.Equal(t, 1, service.calls)

					if method == http.MethodPost {
						require.Equal(t, admin, service.actor)
					}
				} else {
					require.Zero(t, service.calls)
				}
			})
		}
	}
}
