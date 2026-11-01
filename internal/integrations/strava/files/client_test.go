package files_test

import (
	"io"
	"testing"

	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	"github.com/stretchr/testify/assert"
)

func TestStravaActivityFileReadsAllPages(t *testing.T) {
	setup := helpers.NewFileClientTest(t)
	setup.ExpectPage(0, 4)
	setup.ExpectPage(4, len(setup.Data))
	reader, _ := setup.Reader.Open(t.Context(), setup.UserID, setup.File)
	data, _ := io.ReadAll(reader)
	assert.Equal(t, setup.Data, data)
}

func TestStravaActivityFileReadsOnlyTheCurrentPage(t *testing.T) {
	setup := helpers.NewFileClientTest(t)
	setup.ExpectPage(0, 4)
	reader, _ := setup.Reader.Open(t.Context(), setup.UserID, setup.File)
	_, _ = reader.Read(make([]byte, 1))

	assert.Len(t, setup.Client.Calls, 1)
}
