package uploads

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/google/uuid"
	"github.com/tus/tusd/v2/pkg/filelocker"
	"github.com/tus/tusd/v2/pkg/filestore"
	tusd "github.com/tus/tusd/v2/pkg/handler"
)

const ArchiveUploadPath = "/uploads/archives/tus"

var ErrUploadIncomplete = errors.New("finish uploading the ZIP before starting its import")

// ArchiveImporter accepts a reader only after tusd has received the complete ZIP.
type ArchiveImporter interface {
	UploadArchive(context.Context, uuid.UUID, string, activity.Provider, io.Reader) (models.ArchiveStatus, error)
}

// Resumable uses tusd's durable file store in the persistent upload volume.
// Request bytes stream to disk. Completion streams that file through the bucket
// writer; neither step buffers the archive in memory. File locks coordinate
// PATCH, DELETE and completion across API processes sharing this volume.
type Resumable struct {
	store    filestore.FileStore
	locker   filelocker.FileLocker
	handler  http.Handler
	basePath string
	archives ArchiveImporter
}

type uploadOwnerKey struct{}

func NewResumable(directory, endpoint string, archives ArchiveImporter) (*Resumable, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, err
	}

	base, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}

	store := filestore.New(directory)
	store.DirModePerm, store.FileModePerm = 0o700, 0o600
	locker := filelocker.New(directory)
	composer := tusd.NewStoreComposer()
	composer.UseCore(store)
	composer.UseTerminater(store)
	locker.UseIn(composer)

	handler, err := tusd.NewHandler(tusd.Config{
		BasePath: endpoint, StoreComposer: composer, MaxSize: bucket.MaxArchiveBytes,
		DisableDownload: true, DisableConcatenation: true, Cors: &tusd.CorsConfig{Disable: true},
		PreUploadCreateCallback: createArchiveTransfer,
	})
	if err != nil {
		return nil, err
	}

	basePath := strings.TrimSuffix(base.Path, "/")

	return &Resumable{
		store: store, locker: locker, basePath: basePath,
		handler: http.StripPrefix(basePath, handler), archives: archives,
	}, nil
}

func createArchiveTransfer(event tusd.HookEvent) (tusd.HTTPResponse, tusd.FileInfoChanges, error) {
	owner, ok := event.Context.Value(uploadOwnerKey{}).(uuid.UUID)
	filename := event.Upload.MetaData["filename"]

	provider := activity.Provider(event.Upload.MetaData["provider"])
	if !ok || owner == uuid.Nil || len(filename) == 0 || len(filename) > 255 ||
		!strings.EqualFold(path.Ext(filename), activity.ExtensionZIP) || !provider.Valid() ||
		event.Upload.SizeIsDeferred || event.Upload.Size <= 0 {
		failure := tusd.NewError("INVALID_ARCHIVE", ErrUnsupportedArchive.Error(), http.StatusBadRequest)

		return tusd.HTTPResponse{}, tusd.FileInfoChanges{}, failure
	}

	return tusd.HTTPResponse{}, tusd.FileInfoChanges{
		ID:       owner.String() + "_" + uuid.NewString(),
		MetaData: tusd.MetaData{"filename": filename, "provider": string(provider)},
	}, nil
}

// Serve handles the tus protocol after the API has authenticated and resolved its owner.
func (uploads *Resumable) Serve(owner uuid.UUID, writer http.ResponseWriter, request *http.Request) {
	id := strings.Trim(strings.TrimPrefix(request.URL.Path, uploads.basePath), "/")
	if id != "" && !ownsTransfer(owner, id) {
		http.NotFound(writer, request)

		return
	}

	ctx := context.WithValue(request.Context(), uploadOwnerKey{}, owner)
	uploads.handler.ServeHTTP(transferResponse{writer}, request.WithContext(ctx))
}

func ownsTransfer(owner uuid.UUID, id string) bool {
	parts := strings.Split(id, "_")
	if len(parts) != 2 || parts[0] != owner.String() {
		return false
	}

	parsed, err := uuid.Parse(parts[1])

	return err == nil && parsed.String() == parts[1]
}

// Complete is explicitly retried by the browser after tus upload completion.
// Retain/enqueue failures leave the tus file available. The browser terminates
// staging only after receiving this acknowledgement, so a lost response can be retried.
func (uploads *Resumable) Complete(ctx context.Context, owner uuid.UUID, id string,
) (result models.ArchiveStatus, resultErr error) {
	if !ownsTransfer(owner, id) {
		return result, activity.ErrNotFound
	}

	writing, cancel := context.WithCancel(ctx)
	defer cancel()

	lock, err := uploads.locker.NewLock(id)
	if err != nil {
		return result, err
	}

	if err := lock.Lock(writing, cancel); err != nil {
		return result, err
	}
	defer func() { resultErr = errors.Join(resultErr, lock.Unlock()) }()

	upload, err := uploads.store.GetUpload(writing, id)
	if err != nil {
		return result, transferError(err)
	}

	info, err := upload.GetInfo(writing)
	if err != nil {
		return result, err
	}

	if info.SizeIsDeferred || info.Offset != info.Size || info.Size <= 0 {
		return result, ErrUploadIncomplete
	}

	reader, err := upload.GetReader(writing)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, reader.Close()) }()

	return uploads.archives.UploadArchive(writing, owner, info.MetaData["filename"],
		activity.Provider(info.MetaData["provider"]), reader)
}

func transferError(err error) error {
	if failure, ok := errors.AsType[tusd.Error](err); ok && failure.HTTPResponse.StatusCode == http.StatusNotFound {
		return activity.ErrNotFound
	}

	return err
}
