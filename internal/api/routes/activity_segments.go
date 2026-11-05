package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
)

func registerActivitySegments(group huma.API, handler *handlers.Activities) {
	huma.Register(group, huma.Operation{
		OperationID: "getActivitySegmentGroups", Method: http.MethodGet, Path: "/activities/{id}/segments",
		Summary: "Read matched segments for an activity", Tags: []string{"Activities"}, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.SegmentGroups))
	huma.Register(group, huma.Operation{
		OperationID: "getActivitySegmentRuns", Method: http.MethodGet, Path: "/activities/{id}/segments/{segment_id}/efforts",
		Summary: "Read an activity's runs on a segment", Tags: []string{"Activities"}, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.SegmentRuns))
}
