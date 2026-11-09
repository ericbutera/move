package api_test

import (
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/stretchr/testify/require"
)

func TestEveryAdminEndpointRequiresAnEnabledAdministrator(t *testing.T) {
	t.Parallel()

	paths := []struct{ method, path string }{
		{http.MethodGet, "/users"},
		{http.MethodGet, "/users/00000000-0000-4000-8000-000000000001/segments/export"},
		{http.MethodPost, "/users/00000000-0000-4000-8000-000000000001/segments/import"},
		{http.MethodGet, "/users/00000000-0000-4000-8000-000000000001"},
		{http.MethodPatch, "/users/00000000-0000-4000-8000-000000000001"},
		{http.MethodGet, "/activities"},
		{http.MethodGet, "/activities/00000000-0000-4000-8000-000000000001"},
		{http.MethodPost, "/activities/00000000-0000-4000-8000-000000000001/reprocess"},
		{http.MethodPost, "/activities/00000000-0000-4000-8000-000000000001/rebuild"},
		{http.MethodDelete, "/activities/00000000-0000-4000-8000-000000000001"},
		{http.MethodGet, "/feature-flags"},
		{http.MethodPatch, "/feature-flags/example"},
		{http.MethodGet, "/integrations/receipts"},
		{http.MethodGet, "/integrations/receipts/00000000-0000-4000-8000-000000000001"},
		{http.MethodPost, "/integrations/receipts/00000000-0000-4000-8000-000000000001/rerun"},
		{http.MethodGet, "/integrations/strava/users"},
		{http.MethodDelete, "/integrations/strava/users/00000000-0000-4000-8000-000000000001"},
	}

	for _, access := range []string{"anonymous", "user", "disabled"} {
		t.Run(access, func(t *testing.T) {
			t.Parallel()

			server := adminServer(nil, access)

			for _, endpoint := range paths {
				token, expected := "fixture", http.StatusForbidden

				if access == "anonymous" {
					token, expected = "", http.StatusUnauthorized
				}

				result := adminRequest(t, server, endpoint.method, endpoint.path, "{}", token)

				require.Equal(t, expected, result.Code, endpoint.path+": "+result.Body.String())

				require.Equal(t, "no-store", result.Header().Get("Cache-Control"))
			}
		})
	}
}

func TestAdminListsPreserveFiltersAndReturnEmptyArrays(t *testing.T) {
	t.Parallel()

	repository := &adminListRepository{}

	server := adminServer(services.NewAdmin(repository, nil, nil, nil), "admin")

	for _, path := range []string{
		"/users?q=Rider&disabled=true&page=2&per_page=5",
		"/activities?q=Morning&source=strava&sport=ride&page=2&per_page=5",
		"/feature-flags?q=search", "/integrations/receipts?accepted=false",
		"/integrations/strava/users?q=Rider",
	} {
		result := adminRequest(t, server, http.MethodGet, path, "", "fixture")

		require.Equal(t, http.StatusOK, result.Code, result.Body.String())

		require.Contains(t, result.Body.String(), "[]")

		require.Equal(t, "no-store", result.Header().Get("Cache-Control"))
	}

	require.Equal(t, "Rider", repository.users.Q)

	require.Equal(t, "true", repository.users.Disabled)

	require.Equal(t, 2, repository.users.Page)

	require.Equal(t, 5, repository.users.PerPage)

	require.Equal(t, "Morning", repository.activities.Q)

	require.Equal(t, "strava", repository.activities.Source)

	require.Equal(t, models.SportFilter("ride"), repository.activities.Sport)

	require.Equal(t, "false", repository.receipts.Accepted)

	require.Equal(t, "Rider", repository.connections.Q)

	require.Equal(t, "search", repository.flags.Q)
}

func TestAdminRejectsInvalidFiltersAndUnknownFlagUpdates(t *testing.T) {
	t.Parallel()

	server := adminServer(services.NewAdmin(&adminListRepository{}, nil, nil, nil), "admin")

	for _, path := range []string{
		"/users?page=0", "/users?per_page=101", "/users?disabled=maybe",
		"/activities?user_id=invalid", "/activities?sport=flying", "/integrations/receipts?accepted=maybe",
	} {
		result := adminRequest(t, server, http.MethodGet, path, "", "fixture")

		require.Equal(t, http.StatusUnprocessableEntity, result.Code, result.Body.String())
	}

	result := adminRequest(t, server, http.MethodPatch, "/feature-flags/missing", `{"enabled":true}`, "fixture")

	require.Equal(t, http.StatusNotFound, result.Code, result.Body.String())
}
