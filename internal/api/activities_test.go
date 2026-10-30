package api_test

import (
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type activityPage struct {
	Items      []importer.Activity `json:"items"`
	NextCursor string              `json:"next_cursor"`
}

// The API reads saved metadata for the authenticated owner without parsing recordings or starting imports.
func TestActivityListMapsAuthenticatedOwner(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	expected := []importer.Activity{fixtures.New(fixtures.DefaultSeed).PublishedActivity()}
	ownerID := setup.Fixture.Recording.Source.OwnerID
	setup.Service.On("List", mock.Anything, ownerID, mock.Anything).Return(expected, nil).Once()

	request := helpers.AuthenticatedRequest(t, http.MethodGet, "/api/activities", nil)
	response := helpers.ServeRequest(setup.Server(t), request)
	require.Equal(t, http.StatusOK, response.Code)
	page := helpers.DecodeJSON[activityPage](t, response)
	assert.Equal(t, expected, page.Items)
	assert.Empty(t, page.NextCursor)
}
