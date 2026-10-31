package ent

import (
	"context"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/activities"
	entactivityimport "github.com/ericbutera/move/internal/storage/ent/activityimport"
	"github.com/ericbutera/move/internal/storage/ent/activitysource"
	"github.com/google/uuid"
)

const (
	DuplicateCandidateLimit = 100
	DuplicateResultLimit    = 10
)

// FindOverlapCandidates filters the owner's published UTC intervals before the row bound.
// The caller supplies window-expanded bounds; one additional row signals overflow.
func (client *ActivityImportClient) FindOverlapCandidates(
	ctx context.Context, ownerID uuid.UUID, start, end time.Time,
) ([]*ActivityImport, error) {
	return client.Query().Where(
		entactivityimport.OwnerPidEQ(ownerID), entactivityimport.StatusEQ(activityimport.Imported),
		entactivityimport.ActivityIDNotNil(), entactivityimport.EndAtGTE(start), entactivityimport.StartAtLTE(end),
	).Order(Asc(entactivityimport.FieldID)).Limit(DuplicateCandidateLimit + 1).All(ctx)
}

// FindImportedDuplicatesByHash starts from the owner's indexed source hash, regardless of activity dates.
func (client *ActivitySourceClient) FindImportedDuplicatesByHash(
	ctx context.Context, ownerID uuid.UUID, hash string,
) ([]*ActivityImport, error) {
	return client.Query().Where(
		activitysource.OwnerPidEQ(ownerID), activitysource.Sha256EQ(hash),
	).QueryImports().Where(
		entactivityimport.OwnerPidEQ(ownerID), entactivityimport.StatusEQ(activityimport.Imported),
		entactivityimport.ActivityIDNotNil(),
	).Order(Asc(entactivityimport.FieldID)).Limit(DuplicateResultLimit).All(ctx)
}

func (client *ActivityImportClient) FindForOwner(ctx context.Context, ownerID, id uuid.UUID) (*ActivityImport, error) {
	return client.Query().Where(entactivityimport.IDEQ(id), entactivityimport.OwnerPidEQ(ownerID)).Only(ctx)
}

func (client *ActivityImportClient) SaveOutcome(
	ctx context.Context, input activities.SaveActivityInput, outcome activities.Result,
) error {
	command, metadata := input.Command, input.Metadata

	return client.Create().SetID(command.ID).SetOwnerPid(command.OwnerID).SetSourceID(command.FileID).
		SetStatus(outcome.Status).SetNillableActivityID(outcome.ActivityID).SetMetadata(metadata).
		SetDuplicates(outcome.Duplicates).SetStartAt(metadata.Start).SetEndAt(metadata.End).Exec(ctx)
}
