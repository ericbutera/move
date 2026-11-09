package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type adminRegeneration struct {
	handlers.AdminSegmentService

	actor   uuid.UUID
	request models.AdminSegmentRegenerateRequest
	calls   int
	err     error
}

func (service *adminRegeneration) Regenerate(_ context.Context, actor uuid.UUID, request models.AdminSegmentRegenerateRequest) (models.AdminSegmentRegenerateResult, error) {
	service.actor, service.request = actor, request
	service.calls++

	return models.AdminSegmentRegenerateResult{Task: models.WorkflowReference{WorkflowID: "task", RunID: "run"}, SegmentCount: len(request.Body.IDs)}, service.err
}

func TestAdminSegmentRegenerationRequiresAdministratorAndReturnsTask(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()

	for _, access := range []string{"anonymous", "user", "disabled", "admin"} {
		service := &adminRegeneration{}
		credentials := adminAuthentication{owner: uuid.New(), administrator: access == "admin", disabled: access == "disabled"}
		server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), AdminSegments: service})

		token := "fixture"
		if access == "anonymous" {
			token = ""
		}

		response := adminRequest(t, server, http.MethodPost, "/users/"+owner.String()+"/segments/regenerate", `{"ids":["`+id.String()+`"]}`, token)

		if access != "admin" {
			expected := http.StatusForbidden
			if access == "anonymous" {
				expected = http.StatusUnauthorized
			}

			require.Equal(t, expected, response.Code)
			require.Zero(t, service.calls)

			continue
		}

		require.Equal(t, http.StatusAccepted, response.Code, response.Body.String())
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
		require.Equal(t, credentials.owner, service.actor)
		require.Equal(t, owner, service.request.ID)
		require.Equal(t, []uuid.UUID{id}, service.request.Body.IDs)

		var result models.AdminSegmentRegenerateResult
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))
		require.Equal(t, 1, result.SegmentCount)
		require.Equal(t, "task", result.Task.WorkflowID)
	}
}

func TestAdminSegmentRegenerationRejectsEmptySelectionAndPreservesConflicts(t *testing.T) {
	t.Parallel()

	service := &adminRegeneration{err: segment.ErrMutationInProgress}
	credentials := adminAuthentication{owner: uuid.New(), administrator: true}
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), AdminSegments: service})
	path := "/users/" + uuid.NewString() + "/segments/regenerate"
	response := adminRequest(t, server, http.MethodPost, path, `{"ids":[]}`, "fixture")
	require.Equal(t, http.StatusUnprocessableEntity, response.Code)
	require.Zero(t, service.calls)
	response = adminRequest(t, server, http.MethodPost, path, `{"ids":["`+uuid.NewString()+`"]}`, "fixture")
	require.Equal(t, http.StatusConflict, response.Code)
	require.Equal(t, 1, service.calls)

	service.err = models.ErrAdminSegmentSelection

	response = adminRequest(t, server, http.MethodPost, path, `{"ids":["`+uuid.NewString()+`"]}`, "fixture")
	require.Equal(t, http.StatusBadRequest, response.Code)
	require.Equal(t, 2, service.calls)
}
