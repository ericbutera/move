package api_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Only parameter/owner mapping and service response projection belong at the HTTP boundary.
func TestActivityListMapsOwnerCursorAndTypeFilter(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	row := fixtures.New(fixtures.DefaultSeed).PublishedActivity()
	key := importer.Cursor{Start: row.Start, ID: row.ID}
	token, err := pagination.EncodeCursor(key)
	require.NoError(t, err)

	input := importer.ActivityQuery{
		CursorParams: pagination.CursorParams[importer.Cursor]{After: &key, PerPage: 25},
		Filters:      importer.ActivityFilters{ActivityType: activitytypes.MountainBike},
	}
	expected := pagination.CursorPage[importer.Activity]{Items: []importer.Activity{row}, NextCursor: token}
	setup.Service.On("List", mock.Anything, setup.Fixture.Recording.Source.OwnerID, input).
		Return(expected, nil).Once()

	query := url.Values{"cursor": {token}, "per_page": {"25"}, "activity_type": {string(activitytypes.MountainBike)}}
	request := helpers.AuthenticatedRequest(t, http.MethodGet, "/api/activities?"+query.Encode(), nil)
	response := helpers.ServeRequest(setup.Server(t), request)
	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, expected, helpers.DecodeJSON[pagination.CursorPage[importer.Activity]](t, response))
}

func TestActivityListDefaultsToAnUnfilteredCursorPage(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	input := importer.ActivityQuery{PerPage: 50}
	expected := pagination.CursorPage[importer.Activity]{Items: []importer.Activity{}}
	setup.Service.On("List", mock.Anything, setup.Fixture.Recording.Source.OwnerID, input).
		Return(expected, nil).Once()

	request := helpers.AuthenticatedRequest(t, http.MethodGet, "/api/activities", nil)
	response := helpers.ServeRequest(setup.Server(t), request)
	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, expected, helpers.DecodeJSON[pagination.CursorPage[importer.Activity]](t, response))
}
