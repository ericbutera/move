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

type userKey struct{}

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
	userID, ok := event.Context.Value(userKey{}).(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return handler.HTTPResponse{}, handler.FileInfoChanges{}, activities.ErrNotFound
	}

	changes, err := service.CreateUpload(event.Context, userID, event.Upload.MetaData["filename"])

	return handler.HTTPResponse{}, changes, err
}

// CreateUpload reserves durable server work before tus accepts the new upload.
func (service *Service) CreateUpload(
	ctx context.Context, userID uuid.UUID, filename string,
) (handler.FileInfoChanges, error) {
	if userID == uuid.Nil {
		return handler.FileInfoChanges{}, activities.ErrNotFound
	}

	filename = filepath.Base(filename)
	if filename == "." || filename == "" {
		filename = "recording"
	}

	fileID := uuid.New()
	if err := service.submitter.Start(ctx, activities.NewCommand(userID, fileID, false)); err != nil {
		return handler.FileInfoChanges{}, err
	}

	return handler.FileInfoChanges{
		ID: fileID.String(), MetaData: handler.MetaData{"user": userID.String(), "filename": filename},
	}, nil
}

func (service *Service) Handler(userID uuid.UUID) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		path := strings.TrimPrefix(request.URL.Path, strings.TrimSuffix(BasePath, "/"))

		id := strings.Trim(path, "/")
		if id != "" {
			fileID, err := uuid.Parse(id)
			if err != nil {
				http.NotFound(response, request)

				return
			}

			if _, err = service.recordings.info(request.Context(), userID, fileID); err != nil {
				http.NotFound(response, request)

				return
			}
		}

		request = request.WithContext(context.WithValue(request.Context(), userKey{}, userID))
		http.StripPrefix(strings.TrimSuffix(BasePath, "/"), service.handler).ServeHTTP(response, request)
	})
}
