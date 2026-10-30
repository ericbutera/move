package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/auth"
	"github.com/labstack/echo/v5"
)

func registerUploadRoutes(server *echo.Echo, contract huma.API, service UploadService, authentication *auth.Service) {
	handler := &uploadHandler{service: service, authentication: authentication, api: contract}
	identity := &authHandler{service: authentication, api: contract}
	group := huma.NewGroup(contract)
	group.UseMiddleware(identity.authenticate, handler.authorizeOwner)
	group.UseSimpleModifier(secureOperation)

	errors := []int{
		http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusNotFound, http.StatusServiceUnavailable, http.StatusNotAcceptable,
	}
	huma.Register(group, huma.Operation{
		OperationID: "submitImport", Method: http.MethodPost, Path: "/uploads/{id}/import",
		Summary: "Retry an import or approve duplicate publication",
		Tags:    []string{"Imports"}, DefaultStatus: http.StatusAccepted,
		Errors: append(append([]int{}, errors...),
			http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType),
		MaxBodyBytes: 4096,
	}, handler.submit)
	huma.Register(group, huma.Operation{
		OperationID: "getImportStatus", Method: http.MethodGet, Path: "/uploads/{id}/import",
		Summary: "Read saved import state", Tags: []string{"Imports"}, Errors: errors,
	}, handler.status)
	huma.Register(group, huma.Operation{
		OperationID: "listActivities", Method: http.MethodGet, Path: "/activities",
		Summary: "Read a bounded page of saved activity metadata", Tags: []string{"Activities"}, Errors: errors,
	}, handler.activities)

	native := server.Group(apiPrefix, requireBearer(authentication))
	native.POST("/uploads", handler.upload)
	native.POST("/uploads/", handler.upload)
	native.PATCH("/uploads/:id", handler.upload)
	native.HEAD("/uploads/:id", handler.upload)
	documentUploadRoutes(contract)
}

func (handler *uploadHandler) authorizeOwner(ctx huma.Context, next func(huma.Context)) {
	identity, err := requestIdentity(ctx.Context())
	if err != nil {
		writeProblem(handler.api, ctx, err)

		return
	}

	ownerID, err := resolveOwner(ctx.Context(), handler.authentication, identity)
	if err != nil {
		writeProblem(handler.api, ctx, err)

		return
	}

	if handler.service == nil {
		writeProblem(handler.api, ctx, echo.NewHTTPError(http.StatusServiceUnavailable, "imports are unavailable"))

		return
	}

	next(huma.WithValue(ctx, ownerContextKey{}, ownerID))
}
