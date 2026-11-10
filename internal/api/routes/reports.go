package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterReports(contract huma.API, service handlers.ReportService, authentication *auth.Service) {
	handler := handlers.NewReports(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "getReport", Method: http.MethodGet, Path: "/reports",
		Summary: "Read your activity report", Tags: []string{"Reports"}, Errors: []int{400, 401, 403, 409},
	}, identity.ForUser(handler.Read))
	huma.Register(group, huma.Operation{
		OperationID: "exportReport", Method: http.MethodGet, Path: "/reports/export",
		Summary: "Export your complete filtered report as CSV with explicit SI units", Tags: []string{"Reports"}, Errors: []int{400, 401, 403, 409},
	}, identity.ForUser(handler.Export))
}
