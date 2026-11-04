package activities

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	row "github.com/ericbutera/move/internal/storage/ent/activity"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
)

func (repository *Repository) analysisSelection(reference activity.Reference) *ent.ActivityQuery {
	return repository.ownedQuery(reference.UserID, reference.ID).Where(
		row.RecordingIDEQ(reference.RecordingID), row.RecordingSha256EQ(reference.SHA256),
		row.HasRecordingWith(recordingrow.Sha256EQ(reference.SHA256)),
	)
}
