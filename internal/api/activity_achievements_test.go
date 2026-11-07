package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type achievementReader struct {
	reader

	value activity.Saved
}

func (storage achievementReader) List(ctx context.Context, owner uuid.UUID,
	request models.ActivityListRequest,
) (models.ActivityPage, error) {
	if _, err := storage.reader.List(ctx, owner, request); err != nil {
		return models.ActivityPage{}, err
	}

	return models.NewActivityPage(request, []activity.Saved{storage.value}, 1), nil
}

func (storage achievementReader) Get(ctx context.Context, owner, id uuid.UUID) (models.ActivityDetails, error) {
	if _, err := storage.reader.Get(ctx, owner, id); err != nil {
		return models.ActivityDetails{}, err
	}

	return models.ActivityDetails{Saved: storage.value}, nil
}

func TestActivityAPIsExposeGeneratedSummaryFacts(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	credentials := authentication{owner: owner}
	value := activity.Saved{
		ID: id, AchievementCount: new(13),
		RelativeEffort: new(56.25), RelativeEffortMethod: fitness.MethodHeartRateRatio,
		AchievementHighlights: []activity.AchievementHighlight{{
			EffortID:  uuid.New(),
			SegmentID: uuid.New(), SegmentTitle: "Connector", PersonalRank: 1,
		}},
	}
	server := api.NewServer(api.Options{
		Auth: auth.NewService(credentials, credentials), Logger: slog.Default(),
		Activities: achievementReader{reader: reader{owner: owner, activityID: id}, value: value},
	})

	for _, path := range []string{"/api/activities", "/api/activities/" + id.String()} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer fixture")

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		require.Contains(t, response.Body.String(), `"achievement_count":13`)
		require.Contains(t, response.Body.String(), `"relative_effort":56.25`)
		require.Contains(t, response.Body.String(), `"relative_effort_method":"heart-rate-ratio"`)
		require.Contains(t, response.Body.String(), `"segment_title":"Connector"`)
		require.Contains(t, response.Body.String(), `"personal_rank":1`)
	}
}
