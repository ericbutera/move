package api

import (
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/labstack/echo/v5"
	"github.com/samber/lo"
)

func asHTTPError(err error) error {
	switch {
	case errors.Is(err, account.ErrAuthorization):
		return echo.NewHTTPError(http.StatusForbidden, account.ErrAuthorization.Error())
	case errors.Is(err, account.ErrConnected), errors.Is(err, account.ErrDisconnecting):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, account.ErrUnavailable), errors.Is(err, account.ErrGateway):
		return echo.NewHTTPError(http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, bulk.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, bulk.ErrNotFound.Error())
	case errors.Is(err, bulk.ErrRunning), errors.Is(err, bulk.ErrIncomplete):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, bulk.ErrProvider):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, importer.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, importer.ErrNotFound.Error())
	case errors.Is(err, uploads.ErrIncomplete):
		return echo.NewHTTPError(http.StatusConflict, uploads.ErrIncomplete.Error())
	case errors.Is(err, auth.ErrUnauthenticated):
		return echo.NewHTTPError(http.StatusUnauthorized, auth.ErrUnauthenticated.Error())
	case errors.Is(err, auth.ErrAccessDenied):
		return echo.NewHTTPError(http.StatusForbidden, auth.ErrAccessDenied.Error())
	default:
		return err
	}
}

func problem(err error) *huma.ErrorModel {
	if existing, ok := errors.AsType[*huma.ErrorModel](err); ok {
		return existing
	}

	body := &huma.ErrorModel{
		Type: "about:blank", Status: http.StatusInternalServerError,
		Title: http.StatusText(http.StatusInternalServerError), Detail: "The request could not be completed.",
	}
	body.Errors = []*huma.ErrorDetail{{Message: err.Error()}}

	if typed, ok := errors.AsType[*echo.HTTPError](asHTTPError(err)); ok && typed.Code != http.StatusInternalServerError {
		body.Status, body.Title, body.Detail = typed.Code, http.StatusText(typed.Code), typed.Message
		body.Errors = nil
	}

	return body
}

func writeProblem(contract huma.API, ctx huma.Context, err error) {
	body := problem(err)

	ctx.SetHeader("Cache-Control", "no-store")

	if body.Status == http.StatusUnauthorized {
		ctx.SetHeader("WWW-Authenticate", bearerScheme)
	}

	_ = huma.WriteErr(contract, ctx, body.Status, body.Detail)
}

func mapHTTPError(ctx *echo.Context, err error) {
	body := problem(err)

	ctx.Response().Header().Set("Cache-Control", "no-store")

	if body.Status == http.StatusUnauthorized {
		ctx.Response().Header().Set("WWW-Authenticate", bearerScheme)
	}

	echo.ProblemDetailsHTTPErrorHandler(false)(ctx, &echo.ProblemError{
		Type: body.Type, Status: body.Status, Title: body.Title, Detail: body.Detail,
	})
}

func sanitizeProblem(ctx huma.Context, _ string, value any) (any, error) {
	body, ok := value.(*huma.ErrorModel)
	if !ok {
		return value, nil
	}

	sanitized := *body
	sanitized.Type = "about:blank"

	sanitized.Errors = lo.Map(body.Errors, func(detail *huma.ErrorDetail, _ int) *huma.ErrorDetail {
		return &huma.ErrorDetail{Location: detail.Location, Message: detail.Message}
	})
	if body.Status == http.StatusInternalServerError {
		if len(body.Errors) > 0 {
			humaecho.Unwrap(ctx).Logger().ErrorContext(ctx.Context(), "API operation failed", "error", body.Errors[0].Message)
		}

		sanitized.Detail = "The request could not be completed."
		sanitized.Errors = nil
	}

	return &sanitized, nil
}
