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

func TestOriginalUsesUserAndHashShard(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.File
	setup.Repository.On("File", mock.Anything, activityFile.UserID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	_, _ = setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	data, _ := setup.Bucket.ReadAll(t.Context(), setup.Key)
	assert.Equal(t, setup.Fixture.Data, data)
}

func TestRepeatedUploadReusesTheOriginalFile(t *testing.T) {
	for _, layout := range []string{"hash", "year", "flat"} {
		t.Run(layout, func(t *testing.T) {
			setup := helpers.NewActivityFilesTest(t)
			activityFile := setup.Fixture.File

			switch layout {
			case "year":
				activityFile.ObjectKey = path.Join(activityFile.UserID.String(), "2021", activityFile.SHA256)
			case "flat":
				activityFile.ObjectKey = ""
			}

			setup.ReuseFile(activityFile)
			renamed := activities.NewActivityFile(activityFile.UserID, "renamed.gpx", setup.Fixture.Data)
			again, _ := setup.Store.Put(t.Context(), renamed, setup.Fixture.Data)
			assert.Equal(t, activityFile, again)
		})
	}
}

func TestIdenticalBytesArePartitionedByUser(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	userID := fixtures.New(fixtures.DefaultSeed + 1).ImportCommand().UserID
	activityFile := activities.NewActivityFile(userID, setup.Fixture.File.Filename, setup.Fixture.Data)
	setup.Repository.On("File", mock.Anything, userID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	_, _ = setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	key := path.Join(userID.String(), activityFile.SHA256[:2], activityFile.SHA256)
	data, _ := setup.Bucket.ReadAll(t.Context(), key)
	assert.Equal(t, setup.Fixture.Data, data)
}

func TestRetryAfterObjectWritePreservesTheFirstFilename(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := helpers.RetainedActivityFile(t, setup.Bucket, setup.Fixture)
	setup.Repository.On("File", mock.Anything, activityFile.UserID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	renamed := activities.NewActivityFile(activityFile.UserID, "retry.gpx", setup.Fixture.Data)
	result, _ := setup.Store.Put(t.Context(), renamed, setup.Fixture.Data)
	assert.Equal(t, activityFile, result)
}

func TestRetryRecoversAnOriginalWithoutObjectMetadata(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.File
	_ = setup.Bucket.WriteAll(t.Context(), setup.Key, setup.Fixture.Data, nil)
	setup.Repository.On("File", mock.Anything, activityFile.UserID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, activityFile).Return(nil).Once()
	result, _ := setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	assert.Equal(t, activityFile, result)
}

func TestExistingOriginalMustMatchItsContentHash(t *testing.T) {
	setup := helpers.NewActivityFilesTest(t)
	activityFile := setup.Fixture.File
	_ = setup.Bucket.WriteAll(t.Context(), setup.Key, []byte(fixtures.TCXActivity), nil)
	setup.Repository.On("File", mock.Anything, activityFile.UserID, activityFile.ID).Return(activities.ActivityFile{}, activities.ErrNotFound).Once()
	_, err := setup.Store.Put(t.Context(), activityFile, setup.Fixture.Data)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}
