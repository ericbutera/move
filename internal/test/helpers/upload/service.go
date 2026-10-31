package upload

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	storage "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/mock"
	"gocloud.dev/blob"
)

type ServiceTest struct {
	Bucket     *blob.Bucket
	Files      *storage.ActivityFiles
	Fixture    fixtures.ActivityFileFixture
	Repository *helpers.ImportRepositoryMock
	Submitter  *helpers.ImportSubmitterMock
	Service    *uploads.Service
}

func NewServiceTest(tb testing.TB) *ServiceTest {
	tb.Helper()
	bucket := helpers.ObjectBucket(tb)
	repository, submitter := helpers.NewImportRepositoryMock(tb), helpers.NewImportSubmitterMock(tb)
	fixture := fixtures.New(fixtures.DefaultSeed).ActivityFile(
		[]byte(fixtures.GPXActivity), fixtures.WithActivityFileFilename(fixtures.UploadFilename),
	)
	files := storage.NewActivityFiles(bucket, repository)
	fixture.File = activities.NewActivityFile(
		fixture.File.UserID, fixture.File.Filename, fixture.Data, fixtures.ActivityTime(),
	)
	_ = helpers.RetainedActivityFile(tb, bucket, fixture)

	repository.On("CreateImport", mock.Anything, mock.Anything).Return(nil).Maybe()
	repository.On("FailImport", mock.Anything, mock.Anything).Return(nil).Maybe()

	return &ServiceTest{
		Bucket: bucket, Files: files, Fixture: fixture, Repository: repository, Submitter: submitter,
		Service: uploads.NewService(files, repository, submitter),
	}
}

func (setup *ServiceTest) ExpectUploadCreation() *activities.Command {
	setup.ExpectUploadFile()

	return setup.ExpectImportStart()
}

func (setup *ServiceTest) ExpectImportStart() *activities.Command {
	reserved := new(activities.Command)

	setup.Submitter.On("Start", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		*reserved = mockhelpers.Argument[activities.ImportInput](args, 1).Command
	}).Return(nil).Once()

	return reserved
}

func (setup *ServiceTest) ExpectUploadFile() {
	activityFile := setup.Fixture.File
	setup.Repository.On("File", mock.Anything, activityFile.UserID, activityFile.ID).Return(activityFile, nil).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
}

func (setup *ServiceTest) SavedFailureMessages() []string {
	var failures []string

	for _, call := range setup.Repository.Calls {
		if call.Method == "FailImport" {
			failures = append(failures, mockhelpers.Argument[activities.ImportFailure](call.Arguments, 1).Message)
		}
	}

	return failures
}
