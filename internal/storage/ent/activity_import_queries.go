package ent

import (
	"context"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/storage/ent/activityfile"
	entactivityimport "github.com/ericbutera/move/internal/storage/ent/activityimport"
	"github.com/google/uuid"
)

const (
	DuplicateCandidateLimit = 100
	DuplicateResultLimit    = 10
)

// FindOverlapCandidates filters the user's published UTC intervals before the row bound.
// The caller supplies window-expanded bounds; one additional row signals overflow.
func (client *ActivityImportClient) FindOverlapCandidates(
	ctx context.Context, userID uuid.UUID, start, end time.Time,
) ([]*ActivityImport, error) {
	return client.Query().Where(
		entactivityimport.UserPidEQ(userID), entactivityimport.StatusEQ(activityimport.Imported),
		entactivityimport.ActivityIDNotNil(), entactivityimport.EndAtGTE(start), entactivityimport.StartAtLTE(end),
	).Order(Asc(entactivityimport.FieldID)).Limit(DuplicateCandidateLimit + 1).All(ctx)
}

// FindImportedDuplicatesByHash starts from the user's indexed source hash, regardless of activity dates.
func (client *ActivityFileClient) FindImportedDuplicatesByHash(
	ctx context.Context, userID uuid.UUID, hash string,
) ([]*ActivityImport, error) {
	return client.Query().Where(
		activityfile.UserPidEQ(userID), activityfile.Sha256EQ(hash),
	).QueryImports().Where(
		entactivityimport.UserPidEQ(userID), entactivityimport.StatusEQ(activityimport.Imported),
		entactivityimport.ActivityIDNotNil(),
	).Order(Asc(entactivityimport.FieldID)).Limit(DuplicateResultLimit).All(ctx)
}

func (client *ActivityImportClient) FindForUser(ctx context.Context, userID, id uuid.UUID) (*ActivityImport, error) {
	return client.Query().Where(entactivityimport.IDEQ(id), entactivityimport.UserPidEQ(userID)).Only(ctx)
}

func (client *ActivityImportClient) SaveOutcome(
	ctx context.Context, input activities.SaveActivityInput, outcome activities.Result,
) error {
	command, metadata := input.Command, input.Metadata

	return client.Create().SetID(command.ID).SetUserPid(command.UserID).SetFileID(command.FileID).
		SetStatus(outcome.Status).SetNillableActivityID(outcome.ActivityID).SetMetadata(metadata).
		SetDuplicates(outcome.Duplicates).SetStartAt(metadata.Start).SetEndAt(metadata.End).Exec(ctx)
}
