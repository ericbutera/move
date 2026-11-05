package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func (storage reader) SegmentGroups(ctx context.Context, owner uuid.UUID,
	request models.ActivitySegmentsRequest,
) (models.ActivitySegmentGroups, error) {
	if _, err := storage.Get(ctx, owner, request.ID); err != nil {
		return models.ActivitySegmentGroups{}, err
	}

	return models.ActivitySegmentGroups{
		RecordingID: request.ID, Status: "ready", Total: 1, Page: request.Page, PerPage: 25,
		Groups: []models.ActivitySegmentGroup{{
			SegmentID: request.ID, Title: "Test hill",
			EffortCount: 26, BestDurationSeconds: new(10.0),
		}},
	}, nil
}

func (storage reader) SegmentRuns(ctx context.Context, owner uuid.UUID,
	request models.ActivitySegmentRunsRequest,
) (models.ActivitySegmentRuns, error) {
	if _, err := storage.Get(ctx, owner, request.ID); err != nil {
		return models.ActivitySegmentRuns{}, err
	}

	return models.ActivitySegmentRuns{
		RecordingID: request.ID, Status: "ready", Total: 26, Page: request.Page, PerPage: 25,
		Efforts: []models.ActivitySegmentEffort{{ID: request.ID, SegmentID: request.SegmentID, MaxHeartRateBPM: new(155.0)}},
	}, nil
}

func TestActivitySegmentRoutesKeepAuthenticationPagingAndPrivateResponses(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}
	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials, credentials), Logger: slog.Default(),
		Activities: reader{owner: owner, activityID: id},
	})

	prefix := "/api/activities/" + id.String() + "/segments"
	for _, path := range []string{prefix, prefix + "/" + id.String() + "/efforts"} {
		for _, test := range []struct {
			query, token string
			status       int
		}{
			{"?page=2", "fixture", http.StatusOK},
			{"", "", http.StatusUnauthorized},
			{"?page=0", "fixture", http.StatusUnprocessableEntity},
			{"?recording_id=invalid", "fixture", http.StatusBadRequest},
		} {
			response := readSegmentRoute(t, server, path+test.query, test.token)
			require.Equal(t, test.status, response.Code, response.Body.String())
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))

			if test.status == http.StatusOK {
				require.Contains(t, response.Body.String(), `"page":2`)
			}
		}
	}

	response := readSegmentRoute(t, server, "/api/activities/"+uuid.NewString()+"/segments", "fixture")
	require.Equal(t, http.StatusNotFound, response.Code)
}

func readSegmentRoute(t *testing.T, server http.Handler, path, token string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	return response
}
