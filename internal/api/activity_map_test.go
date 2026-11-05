package api_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func (storage reader) Map(ctx context.Context, owner, id uuid.UUID) (models.ActivityMap, error) {
	if _, err := storage.Get(ctx, owner, id); err != nil {
		return models.ActivityMap{}, err
	}

	layer := models.ActivityMapLayer{Status: "empty", Overlays: []models.ActivityMapOverlay{}}

	return models.ActivityMap{
		RecordingID: uuid.New(), Route: activity.NewRouteDisplay(0, 0), Segments: layer, Climbs: layer,
	}, nil
}

func TestActivityMapRouteRequiresOwnedActivity(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}

	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials, credentials), Activities: reader{owner: owner, activityID: id},
	})
	for _, test := range []struct {
		id     uuid.UUID
		token  string
		status int
	}{{id, "fixture", http.StatusOK}, {uuid.New(), "fixture", http.StatusNotFound}, {id, "", http.StatusUnauthorized}} {
		response := readSegmentRoute(t, server, "/api/activities/"+test.id.String()+"/map", test.token)
		require.Equal(t, test.status, response.Code, response.Body.String())
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	}
}
