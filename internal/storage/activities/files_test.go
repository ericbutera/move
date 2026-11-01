package activities_test

import (
	"path"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestOriginalUsesUserAndHashShard(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.ActivityFile
	setup.Repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("SaveActivityFile", mock.Anything, activityFile).Return(nil).Once()
	_, _ = setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	data, _ := setup.Bucket.ReadAll(t.Context(), setup.Key)
	assert.Equal(t, setup.Fixture.Data, data)
}

func TestRepeatedUploadReusesTheOriginalFile(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := helpers.RetainedActivityFile(t, setup.Bucket, setup.Fixture)
	setup.ReuseFile(activityFile)
	renamed := activities.NewActivityFile(activityFile.UserID, "renamed.gpx", setup.Fixture.Data)
	again, _ := setup.Store.Put(t.Context(), renamed, setup.Fixture.Data)
	assert.Equal(t, activityFile, again)
}

func TestIdenticalBytesArePartitionedByUser(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	userID := fixtures.New(fixtures.DefaultSeed + 1).ImportCommand().UserID
	activityFile := activities.NewActivityFile(userID, setup.Fixture.ActivityFile.Filename, setup.Fixture.Data)
	setup.Repository.On("ActivityFile", mock.Anything, userID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("SaveActivityFile", mock.Anything, activityFile).Return(nil).Once()
	_, _ = setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	key := path.Join(userID.String(), activityFile.SHA256[:2], activityFile.SHA256)
	data, _ := setup.Bucket.ReadAll(t.Context(), key)
	assert.Equal(t, setup.Fixture.Data, data)
}

func TestRetryAfterObjectWritePreservesTheFirstFilename(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := helpers.RetainedActivityFile(t, setup.Bucket, setup.Fixture)
	setup.Repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("SaveActivityFile", mock.Anything, activityFile).Return(nil).Once()
	renamed := activities.NewActivityFile(activityFile.UserID, "retry.gpx", setup.Fixture.Data)
	result, _ := setup.Store.Put(t.Context(), renamed, setup.Fixture.Data)
	assert.Equal(t, activityFile, result)
}

func TestRetryRecoversAnOriginalWithoutObjectMetadata(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.ActivityFile
	_ = setup.Bucket.WriteAll(t.Context(), setup.Key, setup.Fixture.Data, nil)
	setup.Repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("SaveActivityFile", mock.Anything, activityFile).Return(nil).Once()
	result, _ := setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	assert.Equal(t, activityFile, result)
}

func TestExistingOriginalRequiresTheExpectedSize(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.ActivityFile
	_ = setup.Bucket.WriteAll(t.Context(), setup.Key, []byte(fixtures.TCXActivity), nil)
	setup.Repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	_, err := setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}

func TestStreamedOriginalRejectsIncompleteBytes(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	file := setup.Fixture.ActivityFile
	setup.Repository.On("ActivityFile", mock.Anything, file.UserID, file.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	_, err := setup.Store.PutReader(t.Context(), file, strings.NewReader("changed original"))
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}

func TestChangedStreamNeverPublishesAnOriginal(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	file := setup.Fixture.ActivityFile
	setup.Repository.On("ActivityFile", mock.Anything, file.UserID, file.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	_, _ = setup.Store.PutReader(t.Context(), file, strings.NewReader("changed original"))
	exists, _ := setup.Bucket.Exists(t.Context(), file.ObjectKey)
	assert.False(t, exists)
}

func TestFailedFileCanBeUploadedAgain(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	file := setup.Fixture.ActivityFile
	setup.ReuseFile(file)
	_, _ = setup.Store.Put(t.Context(), file, setup.Fixture.Data)
	data, _ := setup.Bucket.ReadAll(t.Context(), file.ObjectKey)
	assert.Equal(t, setup.Fixture.Data, data)
}

func TestDeletedFileRequiresAFreshUpload(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	file := setup.Fixture.ActivityFile
	setup.ReuseFile(file)
	_, err := setup.Store.ActivityFile(t.Context(), file.UserID, file.ID)
	assert.ErrorIs(t, err, activities.ErrNotFound)
}

func TestSavingUsesTheAcceptedSourceHash(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	original := setup.Fixture.ActivityFile
	file, _ := activities.NewActivityFileFromHash(original.UserID, original.Filename, strings.Repeat("a", 64), original.Size)
	setup.Repository.On("ActivityFile", mock.Anything, file.UserID, file.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("SaveActivityFile", mock.Anything, file).Return(nil).Once()
	saved, _ := setup.Store.Put(t.Context(), file, setup.Fixture.Data)
	assert.Equal(t, file, saved)
}
