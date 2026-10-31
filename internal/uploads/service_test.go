package uploads_test

import (
	"testing"

	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSubmissionStartsANewAttemptFromTheRetainedOriginal(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	activityFile := setup.Fixture.File
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activityFile, nil).Once()
	started := setup.ExpectImportStart()
	accepted, _ := setup.Service.Submit(t.Context(), activityFile.OwnerID, activityFile.ID)
	assert.Equal(t, *started, accepted)
}

func TestACompletedFileCanBeSubmittedAgain(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	activityFile := setup.Fixture.File
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activityFile, nil).Twice()
	_ = setup.ExpectImportStart()
	_ = setup.ExpectImportStart()
	first, _ := setup.Service.Submit(t.Context(), activityFile.OwnerID, activityFile.ID)
	next, _ := setup.Service.Submit(t.Context(), activityFile.OwnerID, activityFile.ID)
	assert.NotEqual(t, first.ID, next.ID)
}
