package bulk

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/tus/tusd/v2/pkg/filelocker"
	"github.com/tus/tusd/v2/pkg/handler"
)

const Path = "/api/bulk-imports/"

type (
	ownerKey  struct{}
	Transport struct {
		handler *handler.Handler
		store   *bulk.Store
	}
)

func NewTransport(store *bulk.Store, service Service) (*Transport, error) {
	composer := handler.NewStoreComposer()
	store.Files.UseIn(composer)
	filelocker.New(store.Files.Path).UseIn(composer)
	native, err := handler.NewHandler(handler.Config{
		BasePath: Path, StoreComposer: composer, MaxSize: archive.MaxUploadSize,
		DisableDownload: true, DisableTermination: true, DisableConcatenation: true,
		Cors: &handler.CorsConfig{Disable: true},
		PreUploadCreateCallback: func(event handler.HookEvent) (handler.HTTPResponse, handler.FileInfoChanges, error) {
			if event.Upload.Size <= 0 || event.Upload.SizeIsDeferred {
				sizeErr := handler.NewError(
					"ERR_ARCHIVE_SIZE", "Choose a nonempty archive with a declared size", http.StatusBadRequest,
				)

				return handler.HTTPResponse{}, handler.FileInfoChanges{}, sizeErr
			}

			owner, ok := event.Context.Value(ownerKey{}).(uuid.UUID)
			if !ok {
				return handler.HTTPResponse{}, handler.FileInfoChanges{}, bulk.ErrNotFound
			}

			job, createErr := service.Create(
				event.Context, owner, bulk.Provider(event.Upload.MetaData["provider"]), event.Upload.MetaData["filename"],
			)
			if errors.Is(createErr, bulk.ErrProvider) {
				createErr = handler.NewError("ERR_PROVIDER", bulk.ErrProvider.Error(), http.StatusBadRequest)
			}

			if createErr != nil {
				return handler.HTTPResponse{}, handler.FileInfoChanges{}, createErr
			}

			return handler.HTTPResponse{}, handler.FileInfoChanges{ID: job.ID.String(), MetaData: handler.MetaData{
				"owner": owner.String(), "filename": job.Filename, "provider": string(job.Provider),
			}}, nil
		},
	})

	return &Transport{handler: native, store: store}, err
}

func (transport *Transport) Serve(ctx *echo.Context, owner uuid.UUID) error {
	request := ctx.Request()

	id := strings.Trim(strings.TrimPrefix(request.URL.Path, strings.TrimSuffix(Path, "/")), "/")
	if id != "" {
		jobID, err := uuid.Parse(id)
		if err != nil {
			return bulk.ErrNotFound
		}

		if _, err = transport.store.Info(request.Context(), bulk.Key{ID: jobID, OwnerID: owner}); err != nil {
			return err
		}
	}

	request = request.WithContext(context.WithValue(request.Context(), ownerKey{}, owner))

	ctx.Response().Header().Set("Cache-Control", "no-store")
	http.StripPrefix(strings.TrimSuffix(Path, "/"), transport.handler).ServeHTTP(ctx.Response(), request)

	return nil
}
