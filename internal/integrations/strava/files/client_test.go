package files_test

import (
	"io"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	integration "github.com/ericbutera/move/internal/integrations/strava/files"
	stravafixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	"github.com/stretchr/testify/assert"
)

func TestStravaActivityFileReadsAllBytes(t *testing.T) {
	setup := helpers.NewFileClientTest(t)
	reader, _ := setup.Reader.Open(t.Context(), setup.Client.UserID, setup.Client.ActivityFile)
	data, _ := io.ReadAll(reader)
	assert.Equal(t, stravafixtures.ActivityBytes(false), data)
}

func TestStravaActivityFileReadsOnlyTheCurrentPage(t *testing.T) {
	setup := helpers.NewFileClientTest(t)
	reader, _ := setup.Reader.Open(t.Context(), setup.Client.UserID, setup.Client.ActivityFile)
	_, _ = reader.Read(make([]byte, 1))

	assert.Equal(t, 1, setup.Client.Calls)
}

func TestStravaActivityFileRejectsOversizedFiles(t *testing.T) {
	setup := helpers.NewFileClientTest(t)
	setup.Client.ActivityFile.ByteLength = integration.MaxActivityFileSize + 1
	_, err := setup.Reader.Open(t.Context(), setup.Client.UserID, setup.Client.ActivityFile)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}

func TestStravaActivityFileRequiresJSONMediaType(t *testing.T) {
	setup := helpers.NewFileClientTest(t)
	setup.Client.ActivityFile.MediaType = "application/zip"
	_, err := setup.Reader.Open(t.Context(), setup.Client.UserID, setup.Client.ActivityFile)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}
