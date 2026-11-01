package ent

import (
	"context"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/pagination"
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

// FindImportedDuplicatesByFile finds already imported copies of the accepted ActivityFile.
func (client *ActivityImportClient) FindImportedDuplicatesByFile(
	ctx context.Context, userID, fileID uuid.UUID,
) ([]*ActivityImport, error) {
	return client.Query().Where(
		entactivityimport.UserPidEQ(userID), entactivityimport.ActivityFileIDEQ(fileID),
		entactivityimport.StatusEQ(activityimport.Imported), entactivityimport.ActivityIDNotNil(),
	).Order(Asc(entactivityimport.FieldID)).Limit(DuplicateResultLimit).All(ctx)
}

func (client *ActivityImportClient) FindForUser(ctx context.Context, userID, id uuid.UUID) (*ActivityImport, error) {
	return client.Query().Where(
		entactivityimport.IDEQ(id), entactivityimport.UserPidEQ(userID),
	).WithActivityFile().Only(ctx)
}

func (client *ActivityImportClient) SaveResult(
	ctx context.Context, input activities.SaveActivityInput, importResult activities.Result,
) error {
	command, parsedActivity := input.Command, input.ParsedActivity

	return client.Create().SetID(command.ID).SetUserPid(command.UserID).SetActivityFileID(command.ActivityFileID).
		SetStatus(importResult.Status).SetNillableActivityID(importResult.ActivityID).SetParsedActivity(parsedActivity).
		SetDuplicates(importResult.Duplicates).SetStartAt(parsedActivity.Start).SetEndAt(parsedActivity.End).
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

// SaveFailure cannot overwrite a committed activity import result, including after a lost workflow response.
func (client *ActivityImportClient) SaveFailure(ctx context.Context, failure activities.ImportFailure) error {
	return client.Update().Where(
		entactivityimport.IDEQ(failure.Command.ID), entactivityimport.UserPidEQ(failure.Command.UserID),
		entactivityimport.ActivityFileIDEQ(failure.Command.ActivityFileID), entactivityimport.StatusEQ(activities.Processing),
	).SetStatus(activities.Failed).SetError(failure.Message).Exec(ctx)
}

// NeedsActivityFile protects originals used by processing, imported or ignored attempts.
func (client *ActivityImportClient) NeedsActivityFile(ctx context.Context, userID, fileID uuid.UUID) (bool, error) {
	return client.Query().Where(
		entactivityimport.UserPidEQ(userID), entactivityimport.ActivityFileIDEQ(fileID),
		entactivityimport.StatusNEQ(activities.Failed),
	).Exist(ctx)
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
