package activities

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
)

func readAnalysisSessions(ctx context.Context, client *ent.Client, request models.AnalysisRequest,
	result *models.ActivityAnalysis,
) error {
	offset := (request.SessionPage - 1) * models.AnalysisPageSize

	sessions, err := recordings.SessionPage(ctx, client, result.RecordingID, offset, models.AnalysisPageSize)
	if err != nil {
		return err
	}

	for i, session := range sessions {
		result.Sessions = append(result.Sessions, models.ActivitySession{
			SessionIndex: offset + i,
			Sport:        session.NormalizedSport, StartedAt: session.StartedAt, EndedAt: session.EndedAt,
			BoundsConflict: session.BoundsConflict, Metrics: session.Metrics,
		})
	}

	return nil
}
