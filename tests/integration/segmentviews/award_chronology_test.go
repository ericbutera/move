//go:build integration

package segmentviews_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestImportAwardsPreserveExactEffortTimesInsteadOfActivityStarts(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	definition := createDefinition(t, client, owner)
	first := fixtureRecording(owner, 1, 30, "a")
	second := fixtureRecording(owner, 1, 20, "b")
	// The second ride began earlier, but reaches the segment one nanosecond later.
	second.Summary.StartedAt = new(second.Summary.StartedAt.Add(-time.Hour))
	for index := range second.Samples {
		second.Samples[index].Time = new(second.Samples[index].Time.Add(time.Nanosecond))
	}
	firstRef, secondRef := publishValue(t, client, first), publishValue(t, client, second)
	for _, reference := range []activity.Reference{firstRef, secondRef} {
		require.NoError(t, segments.New(client).MatchDefinition(t.Context(), reference, definition.ID))
	}
	views := segmentviews.New(client)
	require.NoError(t, views.CreateAchievements(t.Context(), owner, definition.ID))
	before := readAwardKinds(t, client, owner, definition.ID)
	facts := readAwardFacts(t, client, definition.ID)
	require.Equal(t, []int{0, 1}, []int{facts[0].Nanoseconds, facts[1].Nanoseconds})
	require.Equal(t, map[uuid.UUID]string{firstRef.ID: segment.AwardFirst, secondRef.ID: segment.AwardPersonalBest}, before)
	require.NoError(t, views.CreateAchievements(t.Context(), teststorage.User(t, client), definition.ID))
	require.Equal(t, before, readAwardKinds(t, client, owner, definition.ID))
	require.NoError(t, views.CreateAchievements(t.Context(), owner, definition.ID))
	require.Equal(t, before, readAwardKinds(t, client, owner, definition.ID))
}

func readAwardKinds(t *testing.T, client *ent.Client, owner, id uuid.UUID) map[uuid.UUID]string {
	t.Helper()
	page, err := segmentviews.New(client).Efforts(t.Context(), owner,
		models.SegmentEffortsRequest{ID: id, Page: 1, Sort: "awards"})
	require.NoError(t, err)
	result := map[uuid.UUID]string{}
	for _, effort := range page.Efforts {
		result[effort.ActivityID] = *effort.Award
	}
	return result
}
