package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	bulkhandlers "github.com/ericbutera/move/internal/api/handlers/bulk"
	"github.com/labstack/echo/v5"
	"github.com/samber/lo"
)

func registerBulk(server *echo.Echo, contract huma.API, options Options) {
	handler := bulkhandlers.New(options.Bulk)
	authentication := &authHandler{service: options.Auth, api: contract}
	group := huma.NewGroup(contract)
	group.UseMiddleware(authentication.authenticate)
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		if options.Bulk == nil {
			writeProblem(contract, ctx, echo.NewHTTPError(http.StatusServiceUnavailable, "bulk imports are unavailable"))

			return
		}

		next(ctx)
	})
	group.UseSimpleModifier(secureOperation)

	errors := []int{400, 401, 403, 404, 409, 503}
	huma.Register(group, huma.Operation{
		OperationID: "listBulkImports", Method: http.MethodGet, Path: "/bulk-imports",
		Summary: "Read private Garmin and Strava import jobs", Tags: []string{"Bulk imports"}, Errors: errors,
	}, forOwner(options.Auth, handler.History))
	huma.Register(group, huma.Operation{
		OperationID: "getBulkImport", Method: http.MethodGet, Path: "/bulk-imports/{id}",
		Summary: "Read saved archive inventory and processing progress", Tags: []string{"Bulk imports"}, Errors: errors,
	}, forOwner(options.Auth, handler.Progress))
	huma.Register(group, huma.Operation{
		OperationID: "runBulkImport", Method: http.MethodPost, Path: "/bulk-imports/{id}/run",
		Summary: "Start or retry processing a complete archive", Tags: []string{"Bulk imports"}, Errors: errors,
		DefaultStatus: http.StatusAccepted, MaxBodyBytes: 0,
	}, forOwner(options.Auth, handler.Start))
	huma.Register(group, huma.Operation{
		OperationID: "getBulkImportItems", Method: http.MethodGet, Path: "/bulk-imports/{id}/items",
		Summary: "Read saved per-activity import outcomes", Tags: []string{"Bulk imports"}, Errors: errors,
	}, forOwner(options.Auth, handler.Items))
	documentBulkTransfer(contract)

	if options.Bulk == nil || options.BulkStore == nil {
		return
	}

	transport := lo.Must(bulkhandlers.NewTransport(options.BulkStore, options.Bulk))
	native := server.Group(apiPrefix, requireBearer(options.Auth))
	native.POST("/bulk-imports", forOwnerHTTP(options.Auth, transport.Serve))
	native.POST("/bulk-imports/", forOwnerHTTP(options.Auth, transport.Serve))
	native.PATCH("/bulk-imports/:id", forOwnerHTTP(options.Auth, transport.Serve))
	native.HEAD("/bulk-imports/:id", forOwnerHTTP(options.Auth, transport.Serve))
}
