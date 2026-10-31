package uploads

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activities/files"
	"github.com/google/uuid"
	"github.com/tus/tusd/v2/pkg/filelocker"
	"github.com/tus/tusd/v2/pkg/handler"
)

const BasePath = "/api/uploads/"

type ownerKey struct{}

func NewService(directory string, repository activities.Repository, submitter Submitter) (*Service, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, err
	}

	recordings := NewActivityStore(directory, repository)
	composer := handler.NewStoreComposer()
	recordings.fileStore.UseIn(composer)
	filelocker.New(directory).UseIn(composer)

	service := &Service{repository: repository, submitter: submitter, recordings: recordings}

	server, err := handler.NewHandler(handler.Config{
		BasePath: BasePath, StoreComposer: composer, MaxSize: files.MaxActivitySize,
		DisableDownload: true, DisableTermination: true, DisableConcatenation: true,
		Cors:                    &handler.CorsConfig{Disable: true},
		PreUploadCreateCallback: service.createUpload,
	})
	if err != nil {
		return nil, err
	}

	service.handler = server

	return service, nil
}

func (service *Service) createUpload(event handler.HookEvent) (handler.HTTPResponse, handler.FileInfoChanges, error) {
	ownerID, ok := event.Context.Value(ownerKey{}).(uuid.UUID)
	if !ok || ownerID == uuid.Nil {
		return handler.HTTPResponse{}, handler.FileInfoChanges{}, activities.ErrNotFound
	}

	changes, err := service.CreateUpload(event.Context, ownerID, event.Upload.MetaData["filename"])

	return handler.HTTPResponse{}, changes, err
}

// CreateUpload reserves durable server work before tus accepts the new upload.
func (service *Service) CreateUpload(
	ctx context.Context, ownerID uuid.UUID, filename string,
) (handler.FileInfoChanges, error) {
	if ownerID == uuid.Nil {
		return handler.FileInfoChanges{}, activities.ErrNotFound
	}

	filename = filepath.Base(filename)
	if filename == "." || filename == "" {
		filename = "recording"
	}

	sourceID := uuid.New()
	if err := service.submitter.Start(ctx, activities.NewCommand(ownerID, sourceID, false)); err != nil {
		return handler.FileInfoChanges{}, err
	}

	return handler.FileInfoChanges{
		ID: sourceID.String(), MetaData: handler.MetaData{"owner": ownerID.String(), "filename": filename},
	}, nil
}

func (service *Service) Handler(ownerID uuid.UUID) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		path := strings.TrimPrefix(request.URL.Path, strings.TrimSuffix(BasePath, "/"))

		id := strings.Trim(path, "/")
		if id != "" {
			sourceID, err := uuid.Parse(id)
			if err != nil {
				http.NotFound(response, request)

				return
			}

			if _, err = service.recordings.info(request.Context(), ownerID, sourceID); err != nil {
				http.NotFound(response, request)

				return
			}
		}

		request = request.WithContext(context.WithValue(request.Context(), ownerKey{}, ownerID))
		http.StripPrefix(strings.TrimSuffix(BasePath, "/"), service.handler).ServeHTTP(response, request)
	})
}
