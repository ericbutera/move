package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterWorkflowRuns(contract huma.API, service handlers.WorkflowRunService, authentication *auth.Service) {
	handler := handlers.NewWorkflowRuns(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract, "/admin/workflows")
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser, access.AuthorizeAdmin)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "listAdminWorkflows", Method: http.MethodGet, Path: "",
		Summary: "List workflow runs", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 503},
	}, identity.ForUser(handler.List))
	huma.Register(group, huma.Operation{
		OperationID: "getAdminWorkflow", Method: http.MethodGet, Path: "/{workflow_id}/runs/{run_id}",
		Summary: "Read a workflow run", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 503},
	}, identity.ForUser(handler.Details))
	huma.Register(group, huma.Operation{
		OperationID: "listAdminWorkflowHistory", Method: http.MethodGet, Path: "/{workflow_id}/runs/{run_id}/history",
		Summary: "Read execution events and child runs", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 503},
	}, identity.ForUser(handler.History))
}
