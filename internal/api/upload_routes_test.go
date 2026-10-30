package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Only transport mapping is under test: auth owner, route source and body permission reach the service unchanged.
func TestImportSubmissionMapsOwnerPathAndOptions(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	source := setup.Fixture.Recording.Source
	expected := importer.NewCommand(source.OwnerID, source.ID, true)
	setup.Service.On("Submit", mock.Anything, expected).Return(expected, nil).Once()

	request := helpers.AuthenticatedRequest(t, http.MethodPost,
		uploads.BasePath+source.ID.String()+"/import", strings.NewReader(fixtures.UploadSubmissionBody))
	response := helpers.ServeRequest(setup.Server(t), request)
	require.Equal(t, http.StatusAccepted, response.Code)
	assert.Equal(t, expected, helpers.DecodeJSON[importer.Command](t, response))
}

func TestImportStatusMapsOwnerPathAndQuery(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	source := setup.Fixture.Recording.Source
	command := importer.NewCommand(source.OwnerID, source.ID, true)
	expected := fixtures.ImportedResult(command)
	setup.Service.On("Status", mock.Anything, command).Return(expected, nil).Once()

	request := helpers.AuthenticatedRequest(t, http.MethodGet,
		uploads.BasePath+source.ID.String()+"/import?allow_duplicates=true", nil)
	response := helpers.ServeRequest(setup.Server(t), request)
	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, expected, helpers.DecodeJSON[importer.Result](t, response))
}
