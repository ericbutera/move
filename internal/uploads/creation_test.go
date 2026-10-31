package uploads_test

import (
	"strconv"
	"testing"

	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
)

func TestSingleUploadReservesOnlyTheActivityFlow(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	reserved := setup.ExpectUploadCreation()
	accepted, _ := setup.Service.UploadActivity(t.Context(), setup.Fixture.File.OwnerID, setup.Fixture.File.Filename, setup.Fixture.Data)
	assert.Equal(t, *reserved, accepted)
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
