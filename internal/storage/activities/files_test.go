package activities_test

import (
	"path"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestOriginalUsesTheRecordedYear(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.File
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	_, _ = setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	data, _ := setup.Bucket.ReadAll(t.Context(), setup.Key)
	assert.Equal(t, setup.Fixture.Data, data)
}

func TestRepeatedUploadReusesTheOriginalFile(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.File
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activityFile, nil).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Twice()
	_, _ = setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	renamed := activities.NewActivityFile(activityFile.OwnerID, "renamed.gpx", setup.Fixture.Data, setup.Metadata.Start)
	again, _ := setup.Store.Put(t.Context(), renamed, setup.Fixture.Data)
	assert.Equal(t, activityFile, again)
}

func TestIdenticalBytesArePartitionedByOwner(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	ownerID := fixtures.New(fixtures.DefaultSeed + 1).ImportCommand().OwnerID
	activityFile := activities.NewActivityFile(ownerID, setup.Fixture.File.Filename, setup.Fixture.Data, setup.Metadata.Start)
	setup.Repository.On("File", mock.Anything, ownerID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	_, _ = setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	key := path.Join(ownerID.String(), "2021", setup.Fixture.File.SHA256)
	data, _ := setup.Bucket.ReadAll(t.Context(), key)
	assert.Equal(t, setup.Fixture.Data, data)
}

func TestRetryAfterObjectWritePreservesTheFirstFilename(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := helpers.RetainedActivityFile(t, setup.Bucket, setup.Fixture)
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	renamed := activities.NewActivityFile(activityFile.OwnerID, "retry.gpx", setup.Fixture.Data, setup.Metadata.Start)
	result, _ := setup.Store.Put(t.Context(), renamed, setup.Fixture.Data)
	assert.Equal(t, activityFile, result)
}

func TestExistingOriginalKeepsItsFirstObjectKey(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := helpers.RetainedActivityFile(t, setup.Bucket, setup.Fixture)
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activityFile, nil).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	corrected := activities.NewActivityFile(activityFile.OwnerID, activityFile.Filename, setup.Fixture.Data, fixtures.ActivityTime())
	result, _ := setup.Store.Put(t.Context(), corrected, setup.Fixture.Data)
	assert.Equal(t, setup.Key, result.ObjectKey)
}

func TestRetryRecoversAnOriginalWithoutObjectMetadata(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.File
	_ = setup.Bucket.WriteAll(t.Context(), setup.Key, setup.Fixture.Data, nil)
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	result, _ := setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	assert.Equal(t, activityFile, result)
}

func TestExistingOriginalMustMatchItsContentHash(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.File
	_ = setup.Bucket.WriteAll(t.Context(), setup.Key, []byte(fixtures.TCXActivity), nil)
	setup.Repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	_, err := setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}
