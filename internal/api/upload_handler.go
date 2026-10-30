package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/ericbutera/move/internal/api/extractors"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/importer"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

// UploadService is the application boundary consumed by HTTP handlers.
type UploadService interface {
	Handler(uuid.UUID) http.Handler
	Submit(context.Context, importer.Command) (importer.Command, error)
	Status(context.Context, importer.Command) (importer.Result, error)
	List(context.Context, uuid.UUID, importer.Cursor) ([]importer.Activity, error)
}

type uploadHandler struct {
	service        UploadService
	authentication *auth.Service
}

func (handler *uploadHandler) upload() echo.HandlerFunc {
	return extractors.With(extractors.Owner(handler.authentication), handler.handleUpload)
}

func (handler *uploadHandler) handleUpload(ctx *echo.Context, ownerID uuid.UUID) error {
	handler.service.Handler(ownerID).ServeHTTP(ctx.Response(), ctx.Request())

	return nil
}

func (handler *uploadHandler) submit() echo.HandlerFunc {
	return extractors.With2(extractors.Owner(handler.authentication), extractors.Submission, handler.handleSubmit)
}

func (handler *uploadHandler) handleSubmit(
	ctx *echo.Context, ownerID uuid.UUID, input extractors.ImportParams,
) error {
	command := importer.NewCommand(ownerID, input.UploadID, input.AllowDuplicates)

	accepted, err := handler.service.Submit(ctx.Request().Context(), command)
	if err != nil {
		return err
	}

	return ctx.JSON(http.StatusAccepted, accepted)
}

func (handler *uploadHandler) status() echo.HandlerFunc {
	return extractors.With2(extractors.Owner(handler.authentication), extractors.Submission, handler.handleStatus)
}

func (handler *uploadHandler) handleStatus(
	ctx *echo.Context, ownerID uuid.UUID, input extractors.ImportParams,
) error {
	command := importer.NewCommand(ownerID, input.UploadID, input.AllowDuplicates)

	result, err := handler.service.Status(ctx.Request().Context(), command)
	if err != nil {
		return err
	}

	return ctx.JSON(http.StatusOK, result)
}

func (handler *uploadHandler) activities() echo.HandlerFunc {
	return extractors.With(extractors.Owner(handler.authentication), handler.handleActivities)
}

func (handler *uploadHandler) handleActivities(ctx *echo.Context, ownerID uuid.UUID) error {
	cursor := importer.Cursor{
		Start: time.Date(9999, time.December, 31, 23, 59, 59, 999999999, time.UTC), ID: uuid.Nil,
	}

	if encoded := ctx.QueryParam("cursor"); encoded != "" {
		data, decodeErr := base64.RawURLEncoding.DecodeString(encoded)
		if decodeErr != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid activity cursor")
		}

		if decodeErr = json.Unmarshal(data, &cursor); decodeErr != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid activity cursor")
		}
	}

	rows, err := handler.service.List(ctx.Request().Context(), ownerID, cursor)
	if err != nil {
		return err
	}

	next := ""

	if len(rows) == 50 {
		last := rows[len(rows)-1]

		data, encodeErr := json.Marshal(importer.Cursor{Start: last.Start, ID: last.ID})
		if encodeErr != nil {
			return encodeErr
		}

		next = base64.RawURLEncoding.EncodeToString(data)
	}

	return ctx.JSON(http.StatusOK, struct {
		Items      []importer.Activity `json:"items"`
		NextCursor string              `json:"next_cursor"`
	}{Items: rows, NextCursor: next})
}
