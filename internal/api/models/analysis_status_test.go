package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSavedAnalysisStatus(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name                string
		complete, populated bool
		failure             *string
		want                string
	}{
		{name: "pending", want: "pending"},
		{name: "partial output", populated: true, want: "pending"},
		{name: "empty", complete: true, want: "empty"},
		{name: "ready", complete: true, populated: true, want: "ready"},
		{name: "failed", failure: new("Could not complete"), want: "failed"},
		{name: "retry diagnostic cleared", failure: new(""), want: "pending"},
		{name: "completed retry", complete: true, populated: true, failure: new("Earlier failure"), want: "ready"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, test.want, models.SavedAnalysisStatus(test.complete, test.populated, test.failure))
		})
	}
}

func TestUnavailableProducersAreNotReportedAsCompletedEmptyResults(t *testing.T) {
	t.Parallel()

	value := models.EmptyActivityAnalysis(uuid.New())
	require.Equal(t, models.AnalysisStatus{
		Signals: "pending", Segments: "pending", EffortViews: "pending",
		Laps: "pending", Climbs: "unavailable", HeartRateZones: "unavailable",
	}, value.Status)
}
