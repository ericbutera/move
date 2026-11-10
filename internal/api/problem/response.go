package problem

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/labstack/echo/v5"
	"github.com/samber/lo"
)

func HTTPError(err error) error {
	for _, mapError := range []func(error) error{adminError, segmentError, stravaError, activityError, workflowError, reportError} {
		if mapped := mapError(err); mapped != nil {
			return mapped
		}
	}

	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, models.ErrUserReprocessID):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrFitnessRange), errors.Is(err, models.ErrFitnessHistoryLimit):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, pagination.ErrInvalidPage):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, pagination.ErrInvalidCursor):
		return echo.NewHTTPError(http.StatusBadRequest, pagination.ErrInvalidCursor.Error())
	case errors.Is(err, bucket.ErrTooLarge) || errors.As(err, &tooLarge):
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "Archive exceeds the upload size limit")
	case errors.Is(err, uploads.ErrUploadIncomplete):
		return echo.NewHTTPError(http.StatusConflict, uploads.ErrUploadIncomplete.Error())
	case errors.Is(err, uploads.ErrUnsupportedArchive):
		return echo.NewHTTPError(http.StatusBadRequest, uploads.ErrUnsupportedArchive.Error())
	case errors.Is(err, uploads.ErrUnsupportedFileType):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, auth.ErrUnauthenticated):
		return echo.NewHTTPError(http.StatusUnauthorized, auth.ErrUnauthenticated.Error())
	case errors.Is(err, auth.ErrAccessDenied):
		return echo.NewHTTPError(http.StatusForbidden, auth.ErrAccessDenied.Error())
	default:
		return err
	}
}

const statusClientClosedRequest = 499

func From(err error) *huma.ErrorModel {
	if errors.Is(err, context.Canceled) {
		return &huma.ErrorModel{
			Type: "about:blank", Status: statusClientClosedRequest, Title: "Request canceled",
			Detail: "The client canceled the request.",
		}
	}

	if existing, ok := errors.AsType[*huma.ErrorModel](err); ok {
		return existing
	}

	body := &huma.ErrorModel{
		Type: "about:blank", Status: http.StatusInternalServerError,
		Title: http.StatusText(http.StatusInternalServerError), Detail: "The request could not be completed.",
	}
	body.Errors = []*huma.ErrorDetail{{Message: err.Error()}}

	mapped := HTTPError(err)
	if typed, ok := errors.AsType[*echo.HTTPError](mapped); ok &&
		typed.Code != http.StatusInternalServerError {
		body.Status, body.Title, body.Detail = typed.Code, http.StatusText(typed.Code), typed.Message
		body.Errors = nil
	} else if status := echo.StatusCode(mapped); status >= http.StatusBadRequest && status < http.StatusInternalServerError {
		body.Status = status
		body.Title = http.StatusText(status)
		body.Detail = body.Title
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
			humaecho.Unwrap(ctx).Logger().ErrorContext(ctx.Context(),
				"API operation failed",
				"error",
				body.Errors[0].Message)
		}

		sanitized.Detail = "The request could not be completed."
		sanitized.Errors = nil
	}

	return &sanitized, nil
}
