package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/helpers"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSubmissionStartsANewAttemptFromTheRetainedOriginal(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	activityFile := helpers.RetainedActivityFile(t, setup.Bucket, setup.Fixture)
	setup.Repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).Return(activityFile, nil).Once()
	started := setup.ExpectImportStart()
	accepted, _ := setup.Service.Submit(t.Context(), activityFile.UserID, activityFile.ID)
	assert.Equal(t, *started, accepted)
}

func TestACompletedFileCanBeSubmittedAgain(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	activityFile := helpers.RetainedActivityFile(t, setup.Bucket, setup.Fixture)
	setup.Repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).Return(activityFile, nil).Twice()
	_ = setup.ExpectImportStart()
	_ = setup.ExpectImportStart()
	first, _ := setup.Service.Submit(t.Context(), activityFile.UserID, activityFile.ID)
	next, _ := setup.Service.Submit(t.Context(), activityFile.UserID, activityFile.ID)
	assert.NotEqual(t, first.ID, next.ID)
}

func TestFailedSubmissionSavesAFailedAttempt(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	activityFile := helpers.RetainedActivityFile(t, setup.Bucket, setup.Fixture)
	setup.Repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).Return(activityFile, nil).Once()
	setup.Submitter.On("Start", mock.Anything, mock.Anything).Return(uploads.ErrRunning).Once()
	_, _ = setup.Service.Submit(t.Context(), activityFile.UserID, activityFile.ID)
	assert.Equal(t, []string{"Processing could not be started; upload a fresh file to try again."}, setup.SavedFailureMessages())
}
