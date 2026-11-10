//go:build integration

package reports_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	report "github.com/ericbutera/move/internal/reports"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/reports"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func saved(t *testing.T, client *ent.Client, owner uuid.UUID, sport activity.Sport) *ent.Activity {
	t.Helper()
	id := uuid.New()
	hash := strings.ReplaceAll(id.String(), "-", "") + strings.Repeat("a", 32)
	recording, err := client.Recording.Create().SetID(id).SetUserPid(owner).SetSourceSha256(hash).
		SetSourceURI("fixture/" + id.String()).SetOriginalFilename("fixture.fit").SetSha256(hash).SetKind("activity").
		SetTypeVocabulary("fit").SetTypeProvider("").SetSourceSport("cycling").SetSourceSubsport("").
		SetProviderSportType("").SetProviderLegacyType("").SetTitle("Saved ride").SetSport(sport).
		SetDistanceM(1000).SetAscentM(20).SetMovingSeconds(100).Save(t.Context())
	require.NoError(t, err)
	instant := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	row, err := client.Activity.Create().SetID(uuid.New()).SetUserPid(owner).SetSha256(hash).
		SetRecordingID(recording.ID).SetRecordingSha256(hash).SetSport(sport).SetStartedAt(instant).Save(t.Context())
	require.NoError(t, err)
	return row
}

func TestReportsReadOnlySavedOwnerSelectionWithLocalBoundsAndUserEdits(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	selected := saved(t, client, owner, activity.SportMountainBike)
	saved(t, client, other, activity.SportMountainBike)
	saved(t, client, owner, activity.SportRun)
	deleted := saved(t, client, owner, activity.SportMountainBike)
	require.NoError(t, client.Activity.UpdateOneID(deleted.ID).SetDeletedAt(time.Now()).Exec(t.Context()))
	require.NoError(t, client.Activity.UpdateOneID(selected.ID).SetEditedTitle("My title").Exec(t.Context()))
	repository := reports.New(client)
	request := models.ReportRequest{Report: "summary", Sports: []string{"mountain_bike"}, Timezone: "America/Detroit", StartDate: "2025-12-31", EndDate: "2025-12-31"}
	entries, err := repository.Entries(t.Context(), owner, request)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, "My title", entries[0].Title)
	require.InDelta(t, 1000, *entries[0].Distance, 0.001)
	require.Nil(t, entries[0].AverageHR)
	request.StartDate, request.EndDate = "2026-01-01", "2026-01-01"
	entries, err = repository.Entries(t.Context(), owner, request)
	require.NoError(t, err)
	require.Empty(t, entries)
	request.StartDate, request.EndDate, request.Report, request.Sports = "", "", "cycling-activities", []string{"run"}
	entries, err = repository.Entries(t.Context(), owner, request)
	require.NoError(t, err)
	require.Empty(t, entries)
	require.NoError(t, client.Activity.UpdateOneID(selected.ID).SetRecordingSha256(strings.Repeat("b", 64)).Exec(t.Context()))
	_, err = repository.Entries(t.Context(), owner, models.ReportRequest{Sports: []string{"mountain_bike"}})
	require.ErrorIs(t, err, report.ErrUnavailable)
}
