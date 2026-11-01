package ent

import (
	"context"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/pagination"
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
	return client.Query().Where(
		entactivityimport.IDEQ(id), entactivityimport.UserPidEQ(userID),
	).WithActivityFile().Only(ctx)
}

func (client *ActivityImportClient) SaveOutcome(
	ctx context.Context, input activities.SaveActivityInput, outcome activities.Result,
) error {
	command, parsedActivity := input.Command, input.ParsedActivity

	return client.Create().SetID(command.ID).SetUserPid(command.UserID).SetActivityFileID(command.ActivityFileID).
		SetStatus(outcome.Status).SetNillableActivityID(outcome.ActivityID).SetParsedActivity(parsedActivity).
		SetDuplicates(outcome.Duplicates).SetStartAt(parsedActivity.Start).SetEndAt(parsedActivity.End).
		OnConflictColumns(entactivityimport.FieldID).Update(func(row *ActivityImportUpsert) {
		row.UpdateStatus().UpdateActivityID().UpdateParsedActivity().UpdateDuplicates().
			UpdateStartAt().UpdateEndAt().SetError("")
	}).Exec(ctx)
}

// CreateAttempt reserves the history entry before submitting its workflow.
func (client *ActivityImportClient) CreateAttempt(ctx context.Context, command activities.Command) error {
	return client.Create().SetID(command.ID).SetUserPid(command.UserID).SetActivityFileID(command.ActivityFileID).
		SetStatus(activities.Processing).SetDuplicates([]activities.Duplicate{}).Exec(ctx)
}

// SaveFailure cannot overwrite a committed import/duplicate outcome, including after a lost workflow response.
func (client *ActivityImportClient) SaveFailure(ctx context.Context, failure activities.ImportFailure) error {
	return client.Update().Where(
		entactivityimport.IDEQ(failure.Command.ID), entactivityimport.UserPidEQ(failure.Command.UserID),
		entactivityimport.ActivityFileIDEQ(failure.Command.ActivityFileID), entactivityimport.StatusEQ(activities.Processing),
	).SetStatus(activities.Failed).SetError(failure.Message).Exec(ctx)
}

func (client *ActivityImportClient) CountForUser(ctx context.Context, userID uuid.UUID) (int, error) {
	return client.Query().Where(entactivityimport.UserPidEQ(userID)).Count(ctx)
}

func (client *ActivityImportClient) ListForUser(
	ctx context.Context, userID uuid.UUID, params pagination.Params,
) ([]*ActivityImport, error) {
	return client.Query().Where(entactivityimport.UserPidEQ(userID)).WithActivityFile().
		Order(Desc(entactivityimport.FieldCreatedAt), Desc(entactivityimport.FieldID)).
		Offset(params.Offset()).Limit(params.PerPage).All(ctx)
}
