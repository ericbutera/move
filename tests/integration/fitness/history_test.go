//go:build integration

package fitness_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/fitness"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAllHistoryReadsSavedDaysBeyondTenYearsWithinOwnerAndEnd(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	saveFitnessDays(t, client, owner, []string{"2000-01-01", "2026-11-02", "2026-11-04"})
	saveFitnessDays(t, client, other, []string{"2026-11-01"})
	now := time.Date(2026, time.November, 3, 12, 0, 0, 0, time.UTC)
	repository := fitness.New(client)
	history, err := repository.History(t.Context(), owner, models.FitnessRequest{AllTime: true}, now)
	require.NoError(t, err)
	require.Len(t, history.Points, 2)
	require.Equal(t, "2000-01-01", history.Points[0].Date)
	require.Equal(t, "2026-11-02", history.Points[1].Date)
	recent, err := repository.History(t.Context(), owner, models.FitnessRequest{}, now)
	require.NoError(t, err)
	require.Equal(t, history.Points[1:], recent.Points)
}

func TestOversizedAllHistoryReturnsNoPartialDailySeries(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	now := time.Date(2026, time.November, 3, 0, 0, 0, 0, time.UTC)
	_, err := client.ExecContext(t.Context(), `INSERT INTO fitness_daily
 (id,user_pid,day,training_load,activity_count,estimated_count,fitness,fatigue,form)
 SELECT gen_random_uuid(),$1,$2::date-day_offset,0,0,0,0,0,0 FROM generate_series(0,$3) AS days(day_offset)`,
		owner, now.Format(time.DateOnly), models.MaxFitnessHistoryPoints)
	require.NoError(t, err)
	history, err := fitness.New(client).History(t.Context(), owner, models.FitnessRequest{AllTime: true}, now)
	require.ErrorIs(t, err, models.ErrFitnessHistoryLimit)
	require.Empty(t, history.Points)
}

func saveFitnessDays(t *testing.T, client *ent.Client, owner uuid.UUID, dates []string) {
	t.Helper()
	for _, date := range dates {
		day, err := time.Parse(time.DateOnly, date)
		require.NoError(t, err)
		require.NoError(t, client.FitnessDay.Create().SetUserPid(owner).SetDay(day).
			SetTrainingLoad(10).SetActivityCount(1).SetEstimatedCount(0).SetFitness(12).SetFatigue(15).SetForm(-3).Exec(t.Context()))
	}
}
