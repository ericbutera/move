package problem

import (
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/labstack/echo/v5"
	"github.com/samber/lo"
)

func HTTPError(err error) error {
	switch {
	case errors.Is(err, account.ErrAuthorization):
		return echo.NewHTTPError(http.StatusForbidden, account.ErrAuthorization.Error())
	case errors.Is(err, account.ErrConnected), errors.Is(err, account.ErrDisconnecting):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, account.ErrUnavailable), errors.Is(err, account.ErrGateway):
		return echo.NewHTTPError(http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, activities.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, activities.ErrNotFound.Error())
	case errors.Is(err, uploads.ErrActivityUpload):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, uploads.ErrRunning):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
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

func From(err error) *huma.ErrorModel {
	if existing, ok := errors.AsType[*huma.ErrorModel](err); ok {
		return existing
	}

	body := &huma.ErrorModel{
		Type: "about:blank", Status: http.StatusInternalServerError,
		Title: http.StatusText(http.StatusInternalServerError), Detail: "The request could not be completed.",
	}
	body.Errors = []*huma.ErrorDetail{{Message: err.Error()}}

	if typed, ok := errors.AsType[*echo.HTTPError](HTTPError(err)); ok && typed.Code != http.StatusInternalServerError {
		body.Status, body.Title, body.Detail = typed.Code, http.StatusText(typed.Code), typed.Message
		body.Errors = nil
	}

	return body
}

func Write(contract huma.API, ctx huma.Context, err error) {
	body := From(err)

	ctx.SetHeader("Cache-Control", "no-store")

	if body.Status == http.StatusUnauthorized {
		ctx.SetHeader("WWW-Authenticate", "Bearer")
	}

	_ = huma.WriteErr(contract, ctx, body.Status, body.Detail)
}

func Sanitize(ctx huma.Context, _ string, value any) (any, error) {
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
