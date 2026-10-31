package helpers

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"github.com/tus/tusd/v2/pkg/filestore"
	"github.com/tus/tusd/v2/pkg/handler"
)

type UploadServiceTest struct {
	Directory  string
	Recordings *uploads.ActivityStore
	Fixture    fixtures.ActivityFileFixture
	Repository *ImportRepositoryMock
	Submitter  *ImportSubmitterMock
	Service    *uploads.Service
}

func NewUploadServiceTest(tb testing.TB) *UploadServiceTest {
	tb.Helper()
	directory := tb.TempDir()
	repository, submitter := NewImportRepositoryMock(tb), NewImportSubmitterMock(tb)
	fixture := fixtures.New(fixtures.DefaultSeed).ActivityFile(
		[]byte(fixtures.GPXActivity), fixtures.WithActivityFileFilename(fixtures.UploadFilename),
	)
	service := lo.Must(uploads.NewService(directory, repository, submitter))
	CompletedUpload(tb, directory, fixture)

	return &UploadServiceTest{
		Directory: directory, Recordings: uploads.NewActivityStore(directory, repository),
		Fixture: fixture, Repository: repository, Submitter: submitter, Service: service,
	}
}

func CompletedUpload(tb testing.TB, directory string, fixture fixtures.ActivityFileFixture) {
	tb.Helper()

	store := filestore.New(directory)
	store.DirModePerm, store.FileModePerm = 0o700, 0o600
	source := fixture.Source
	upload := lo.Must(store.NewUpload(tb.Context(), handler.FileInfo{
		ID: source.ID.String(), Size: source.Size,
		MetaData: handler.MetaData{"owner": source.OwnerID.String(), "filename": source.Filename},
	}))
	_ = lo.Must(upload.WriteChunk(tb.Context(), 0, bytes.NewReader(fixture.Data)))
}

func NewIncompleteUploadServiceTest(tb testing.TB) *UploadServiceTest {
	tb.Helper()
	setup := NewUploadServiceTest(tb)
	path := filepath.Join(setup.Directory, setup.Fixture.Source.ID.String())
	lo.Must0(os.Truncate(path, setup.Fixture.Source.Size-1))

	return setup
}

func (setup *UploadServiceTest) ExpectUploadCreation() *activities.Command {
	reserved := new(activities.Command)

	setup.Submitter.On("Start", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		*reserved = captured[activities.Command](args, 1)
	}).Return(nil).Once()

	return reserved
}
