package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterHeartRateProfiles(contract huma.API, service handlers.HeartRateProfileService,
	authentication *auth.Service,
) {
	handler := handlers.NewHeartRateProfiles(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "listHeartRateProfiles", Method: http.MethodGet,
		Path: "/account/heart-rate-zones", Summary: "Read your dated heart-rate settings", Tags: []string{"Account"},
		Errors: []int{401, 403, 400},
	}, identity.ForUser(handler.List))
	huma.Register(group, huma.Operation{
		OperationID: "saveHeartRateProfile", Method: http.MethodPatch,
		Path: "/account/heart-rate-zones", Summary: "Save your dated heart-rate settings", Tags: []string{"Account"},
		Errors: []int{401, 403, 400, 422},
	}, identity.ForUser(handler.Save))
}
