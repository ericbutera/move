package uploads

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/recording"
	"github.com/google/uuid"
	"github.com/tus/tusd/v2/pkg/filelocker"
	"github.com/tus/tusd/v2/pkg/filestore"
	"github.com/tus/tusd/v2/pkg/handler"
)

const BasePath = "/api/uploads/"

type ownerKey struct{}

func NewService(directory string, repository importer.Repository, submitter Submitter) (*Service, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, err
	}

	store := filestore.New(directory)
	store.DirModePerm, store.FileModePerm = 0o700, 0o600
	composer := handler.NewStoreComposer()
	store.UseIn(composer)
	filelocker.New(directory).UseIn(composer)

	server, err := handler.NewHandler(handler.Config{
		BasePath: BasePath, StoreComposer: composer, MaxSize: recording.MaxRecordingSize,
		DisableDownload: true, DisableTermination: true, DisableConcatenation: true,
		Cors:                    &handler.CorsConfig{Disable: true},
		PreUploadCreateCallback: createUpload,
	})
	if err != nil {
		return nil, err
	}

	return &Service{repository: repository, submitter: submitter, store: store, handler: server}, nil
}

func createUpload(event handler.HookEvent) (handler.HTTPResponse, handler.FileInfoChanges, error) {
	ownerID, ok := event.Context.Value(ownerKey{}).(uuid.UUID)
	if !ok || ownerID == uuid.Nil {
		return handler.HTTPResponse{}, handler.FileInfoChanges{}, importer.ErrNotFound
	}

	filename := filepath.Base(event.Upload.MetaData["filename"])
	if filename == "." || filename == "" {
		filename = "recording"
	}

	changes := handler.FileInfoChanges{
		ID: uuid.NewString(), MetaData: handler.MetaData{"owner": ownerID.String(), "filename": filename},
	}

	return handler.HTTPResponse{}, changes, nil
}

func (service *Service) info(ctx context.Context, ownerID, sourceID uuid.UUID) (handler.FileInfo, error) {
	upload, err := service.store.GetUpload(ctx, sourceID.String())
	if err != nil {
		return handler.FileInfo{}, importer.ErrNotFound
	}

	info, err := upload.GetInfo(ctx)
	if err != nil {
		return info, err
	}

	if info.MetaData["owner"] != ownerID.String() {
		return handler.FileInfo{}, importer.ErrNotFound
	}

	return info, nil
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

			if _, err = service.info(request.Context(), ownerID, sourceID); err != nil {
				http.NotFound(response, request)

				return
			}
		}

		request = request.WithContext(context.WithValue(request.Context(), ownerKey{}, ownerID))
		http.StripPrefix(strings.TrimSuffix(BasePath, "/"), service.handler).ServeHTTP(response, request)
	})
}
