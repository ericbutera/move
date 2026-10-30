package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Body fields cannot replace the trusted owner or route upload identity.
func TestImportRejectsOwnerInjection(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	path := uploads.BasePath + setup.Fixture.Recording.Source.ID.String() + "/import"
	request := helpers.AuthenticatedRequest(t, http.MethodPost, path, strings.NewReader(`{"owner_id":"untrusted"}`))
	response := helpers.ServeRequest(setup.Server(t), request)

	require.Equal(t, http.StatusUnprocessableEntity, response.Code)
	assert.Equal(t, "application/problem+json", response.Header().Get("Content-Type"))
	body := helpers.DecodeJSON[huma.ErrorModel](t, response)
	require.NotEmpty(t, body.Errors)
	assert.NotContains(t, response.Body.String(), "untrusted")
	assert.NotContains(t, response.Body.String(), "\"value\"")
}

func TestMalformedImportBodyReturnsProblem(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	path := uploads.BasePath + setup.Fixture.Recording.Source.ID.String() + "/import"
	request := helpers.AuthenticatedRequest(t, http.MethodPost, path, strings.NewReader("{"))
	response := helpers.ServeRequest(setup.Server(t), request)

	require.Equal(t, http.StatusBadRequest, response.Code)
	assert.Equal(t, http.StatusBadRequest, helpers.DecodeJSON[huma.ErrorModel](t, response).Status)
}

func TestImportConflictReturnsProblem(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	source := setup.Fixture.Recording.Source
	command := importer.NewCommand(source.OwnerID, source.ID, false)
	setup.Service.On("Submit", mock.Anything, command).Return(importer.Command{}, uploads.ErrIncomplete).Once()

	request := helpers.AuthenticatedRequest(t, http.MethodPost, uploads.BasePath+source.ID.String()+"/import", nil)
	response := helpers.ServeRequest(setup.Server(t), request)

	require.Equal(t, http.StatusConflict, response.Code)
	body := helpers.DecodeJSON[huma.ErrorModel](t, response)
	assert.Equal(t, uploads.ErrIncomplete.Error(), body.Detail)
}

// Application failures must not disclose internal diagnostics to browser callers.
func TestUnexpectedImportFailureIsSanitized(t *testing.T) {
	setup := helpers.NewUploadAPITest(t)
	source := setup.Fixture.Recording.Source
	command := importer.NewCommand(source.OwnerID, source.ID, false)
	setup.Service.On("Submit", mock.Anything, command).
		Return(importer.Command{}, assert.AnError).Once()

	request := helpers.AuthenticatedRequest(t, http.MethodPost, uploads.BasePath+source.ID.String()+"/import", nil)
	response := helpers.ServeRequest(setup.Server(t), request)

	require.Equal(t, http.StatusInternalServerError, response.Code)
	assert.NotContains(t, response.Body.String(), assert.AnError.Error())
	assert.Empty(t, helpers.DecodeJSON[huma.ErrorModel](t, response).Errors)
}

func TestJSONAndNativeRoutesRequireIdentity(t *testing.T) {
	for _, input := range []struct{ method, path string }{
		{http.MethodGet, "/api/auth/current"}, {http.MethodPost, "/api/uploads"},
	} {
		t.Run(input.path, func(t *testing.T) {
			response := helpers.ServeRequest(helpers.ReadyAPIServer(), helpers.JSONRequest(t, input.method, input.path, nil))
			require.Equal(t, http.StatusUnauthorized, response.Code)
			assert.Equal(t, "application/problem+json", response.Header().Get("Content-Type"))
			assert.Equal(t, "Bearer", response.Header().Get("WWW-Authenticate"))
		})
	}
}
