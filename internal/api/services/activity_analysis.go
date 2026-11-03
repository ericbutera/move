package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

// Analysis checks access once and returns the empty card contract until producers exist.
func (service *Activities) Analysis(ctx context.Context, owner, id uuid.UUID) (models.ActivityAnalysis, error) {
	recordingID, err := service.repository.SelectedRecording(ctx, owner, id)
	if err != nil {
		return models.ActivityAnalysis{}, err
	}

	return models.EmptyActivityAnalysis(recordingID), nil
}
