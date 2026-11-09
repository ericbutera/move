package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterSegmentViews(contract huma.API, service handlers.SegmentViewService, authentication *auth.Service) {
	handler := handlers.NewSegmentViews(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "getSegmentRoute", Method: http.MethodGet,
		Path: "/segments/{id}/route", Summary: "Read the saved segment route", Tags: []string{"Segments"},
		Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Route))
	huma.Register(group, huma.Operation{
		OperationID: "getSegmentEfforts", Method: http.MethodGet,
		Path: "/segments/{id}/efforts", Summary: "Read personal efforts or the global top-ten leaderboard",
		Tags:   []string{"Segments"},
		Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Efforts))
	huma.Register(group, huma.Operation{
		OperationID: "getSegmentYearlyBests", Method: http.MethodGet,
		Path: "/segments/{id}/yearly-bests", Summary: "Read yearly personal bests", Tags: []string{"Segments"},
		Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.YearlyBests))
	huma.Register(group, huma.Operation{
		OperationID: "getSegmentProgress", Method: http.MethodGet, Path: "/segments/{id}/progress",
		Summary: "Read saved segment progress for a calendar range", Tags: []string{"Segments"}, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Progress))

	huma.Register(group, huma.Operation{
		OperationID: "getSegmentSplits", Method: http.MethodGet, Path: "/segments/{id}/splits",
		Summary: "Read segment split times and theoretical best", Tags: []string{"Segments"}, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Splits))
	huma.Register(group, huma.Operation{
		OperationID: "getSegmentComparison", Method: http.MethodGet,
		Path: "/segments/{id}/comparison", Summary: "Compare selected segment attempts", Tags: []string{"Segments"},
		Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Comparison))
}
