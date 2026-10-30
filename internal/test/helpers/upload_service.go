package helpers

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/require"
	"github.com/tus/tusd/v2/pkg/filestore"
	"github.com/tus/tusd/v2/pkg/handler"
)

type UploadServiceTest struct {
	Directory  string
	Recordings *uploads.RecordingStore
	Fixture    fixtures.RecordingFixture
	Repository *ImportRepositoryMock
	Submitter  *ImportSubmitterMock
	Service    *uploads.Service
}

func NewUploadServiceTest(tb testing.TB) *UploadServiceTest {
	tb.Helper()

	directory := tb.TempDir()
	repository := NewImportRepositoryMock(tb)
	submitter := NewImportSubmitterMock(tb)
	fixture := fixtures.New(fixtures.DefaultSeed).Recording(
		[]byte(fixtures.GPXRecording), fixtures.WithRecordingFilename(fixtures.UploadFilename),
	)
	service, err := uploads.NewService(directory, repository, submitter)
	require.NoError(tb, err)
	CompletedUpload(tb, directory, fixture)

	return &UploadServiceTest{
		Directory: directory, Recordings: uploads.NewRecordingStore(directory, repository),
		Fixture: fixture, Repository: repository, Submitter: submitter, Service: service,
	}
}

// CompletedUpload seeds the library's completed-file fixture without replaying the tus HTTP protocol.
func CompletedUpload(tb testing.TB, directory string, fixture fixtures.RecordingFixture) {
	tb.Helper()

	store := filestore.New(directory)
	store.DirModePerm, store.FileModePerm = 0o700, 0o600
	source := fixture.Source
	upload, err := store.NewUpload(tb.Context(), handler.FileInfo{
		ID: source.ID.String(), Size: source.Size,
		MetaData: handler.MetaData{"owner": source.OwnerID.String(), "filename": source.Filename},
	})
	require.NoError(tb, err)
	_, err = upload.WriteChunk(tb.Context(), 0, bytes.NewReader(fixture.Data))
	require.NoError(tb, err)
}

func NewIncompleteUploadServiceTest(tb testing.TB) *UploadServiceTest {
	tb.Helper()
	setup := NewUploadServiceTest(tb)
	path := filepath.Join(setup.Directory, setup.Fixture.Source.ID.String())
	require.NoError(tb, os.Truncate(path, setup.Fixture.Source.Size-1))

	return setup
}
