package uploads_test

import (
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
)

func TestUploadStoresTheOriginalBeforeContentParsing(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	setup.Fixture.Data = []byte(fixtures.UnparsedActivity)
	setup.Fixture.ActivityFile = activities.NewActivityFile(setup.Fixture.ActivityFile.UserID, fixtures.UploadFilename, setup.Fixture.Data)
	_ = setup.ExpectUploadCreation()
	_, _ = setup.Service.UploadActivity(t.Context(), setup.Fixture.ActivityFile.UserID, setup.Fixture.ActivityFile.Filename, setup.Fixture.Data)
	data, _ := setup.Bucket.ReadAll(t.Context(), setup.Fixture.ActivityFile.ObjectKey)
	assert.Equal(t, setup.Fixture.Data, data)
}

func TestSingleUploadRequiresLessThanFiftyMegabytes(t *testing.T) {
	for _, example := range []struct {
		size  int64
		valid bool
	}{
		{0, false}, {1, true}, {49_999_999, true}, {50_000_000, false},
	} {
		t.Run(strconv.FormatInt(example.size, 10), func(t *testing.T) {
			assert.Equal(t, example.valid, uploads.ValidateActivityUpload("ride.gpx", example.size) == nil)
		})
	}
}
