package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/activityachievement"
	"github.com/ericbutera/move/internal/storage/ent/predicate"
	segmentrow "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/ent/segmenteffort"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segmentstate"
	"github.com/google/uuid"
)

// MatchActivity consumes the exact selected native snapshot and its saved edges.
// A late activity task cannot publish into a replacement or deleted activity.
// Each definition is calculated once for its personal and global outputs.
func (repository *Repository) MatchActivity(ctx context.Context, reference activity.Reference) error {
	input, err := repository.matchingInput(ctx, reference)
	if errors.Is(err, activity.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	after := uuid.Nil
	for {
		definitions, err := repository.definitionRows(ctx, after)
		if err != nil {
			return err
		}

		for _, definition := range definitions {
			if err := repository.matchActivityRoute(ctx, reference, input, definition); err != nil {
				return err
			}

			after = definition.ID
		}

		if len(definitions) < 25 {
			return nil
		}
	}
}

func selectedActivity(ctx context.Context, client *ent.Client, reference activity.Reference) (*ent.Activity, error) {
	row, err := client.Activity.Query().Where(activityrow.IDEQ(reference.ID), activityrow.UserPidEQ(reference.UserID),
		activityrow.RecordingIDEQ(reference.RecordingID), activityrow.RecordingSha256EQ(reference.SHA256),
		activityrow.DeletedAtIsNil()).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, activity.ErrNotFound
	}

	return row, err
}

func (repository *Repository) replaceEfforts(ctx context.Context, reference activity.Reference,
	definition segment.Reference, projection matchProjection, sport activity.Sport, rematch bool,
) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := replaceEfforts(ctx, tx.Client(), reference, definition, projection, sport, rematch); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func replaceEfforts(ctx context.Context, client *ent.Client, reference activity.Reference,
	definition segment.Reference, projection matchProjection, sport activity.Sport, rematch bool,
) error {
	publish, err := lockMatchPublication(ctx, client, reference, definition, sport, rematch)
	if err != nil || !publish {
		return err
	}

	id := definition.ID

	awards, err := importAwards(ctx, client, reference, id, projection.efforts)
	if err != nil {
		return err
	}

	if _, err := client.ExecContext(ctx, `INSERT INTO segment_match_results(recording_id,segment_id,effort_count)
 VALUES($1,$2,$3) ON CONFLICT(recording_id,segment_id) DO UPDATE SET effort_count=EXCLUDED.effort_count`,
		reference.RecordingID, id, len(projection.efforts)); err != nil {
		return err
	}

	if _, err := client.ActivityAchievement.Delete().Where(activityachievement.IDEQ(reference.ID),
		activityachievement.RecordingIDEQ(reference.RecordingID)).Exec(ctx); err != nil {
		return err
	}

	if _, err := client.SegmentEffort.Delete().Where(segmenteffort.RecordingIDEQ(reference.RecordingID),
		segmenteffort.SegmentIDEQ(id)).Exec(ctx); err != nil {
		return err
	}

	if err := writeEfforts(ctx, client, reference, id, projection.efforts, awards); err != nil {
		return err
	}

	if err := writeRunSummary(ctx, client, reference, id, projection.efforts); err != nil {
		return err
	}

	if err := writeMatchRoute(ctx, client, reference, id, projection.route); err != nil {
		return err
	}

	return segmentstate.InvalidateRecording(ctx, client, reference)
}

// Hold the definition through publication so a concurrent delete cannot leave
// either a result or effort for a definition that no longer exists.
func lockDefinition(ctx context.Context, client *ent.Client, reference segment.Reference) (bool, error) {
	_, err := client.Segment.Query().Where(segmentrow.IDEQ(reference.ID), segmentrow.UserPidEQ(reference.UserID),
		segmentrow.Sha256EQ(reference.SHA256), segmentrow.CreatedAtEQ(reference.CreatedAt)).
		Select(segmentrow.FieldID).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}

	return err == nil, err
}

func (repository *Repository) matchingInput(ctx context.Context,
	reference activity.Reference,
) (matchingInput, error) {
	selected, err := selectedActivity(ctx, repository.client, reference)
	if err != nil {
		return matchingInput{}, err
	}

	value, decisions, err := recordings.New(repository.client).DerivedInput(ctx, reference.UserID, reference.RecordingID)
	if err != nil {
		return matchingInput{}, err
	}

	observations, err := segment.Observations(value.Samples, decisions)
	if err != nil {
		return matchingInput{}, err
	}

	allowed := recording.SupportedSamples(value, selected.Sport, activity.Sport.SupportsCyclingRoute)

	eligible := observations[:0]
	for _, observation := range observations {
		if allowed[observation.Sample] {
			eligible = append(eligible, observation)
		}
	}

	observations = eligible

	return matchingInput{
		sport: selected.Sport, observations: observations, samples: value.Samples, decisions: decisions,
	}, nil
}

// MatchDefinition bounds one Activity to one immutable definition.
func (repository *Repository) MatchDefinition(ctx context.Context, reference activity.Reference, id uuid.UUID) error {
	return repository.matchDefinition(ctx, reference, id, true)
}

// EnsureDefinition reuses the completed result for these immutable input identities.
func (repository *Repository) EnsureDefinition(ctx context.Context, reference activity.Reference, id uuid.UUID) error {
	return repository.matchDefinition(ctx, reference, id, false)
}

func (repository *Repository) matchDefinition(ctx context.Context, reference activity.Reference, id uuid.UUID, rematch bool) error {
	privateDone, err := matchPublished(ctx, repository.client, reference.RecordingID, id)
	if err != nil {
		return err
	}

	globalDone, err := repository.globalMatchPublished(ctx, reference.RecordingID, id)
	if err != nil || (!rematch && privateDone && globalDone) {
		return err
	}

	definition, projection, sport, err := repository.definitionProjection(ctx, reference, id)
	if errors.Is(err, activity.ErrNotFound) || errors.Is(err, segment.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	if rematch || !privateDone {
		if err := repository.replaceEfforts(ctx, reference, definition, projection, sport, rematch); err != nil {
			return err
		}
	}

	if rematch || !globalDone {
		return repository.replaceGlobalMatch(ctx, reference, definition, projection, sport)
	}

	return nil
}

func (repository *Repository) matchActivityRoute(ctx context.Context, reference activity.Reference, input matchingInput, saved *ent.Segment) error {
	points, err := ReadPoints(ctx, repository.client, saved.ID)
	if err != nil {
		return err
	}

	definition := segment.Definition{SavedSegment: summary(saved, reference.UserID), Points: points}

	projection, err := input.match(definition)
	if err != nil {
		return err
	}

	source := definition.Reference(saved.UserPid)
	if err := repository.replaceEfforts(ctx, reference, source, projection, input.sport, true); err != nil {
		return err
	}

	published, err := repository.globalMatchPublished(ctx, reference.RecordingID, saved.ID)
	if err != nil || published {
		return err
	}

	return repository.replaceGlobalMatch(ctx, reference, source, projection, input.sport)
}

func (repository *Repository) DefinitionIDs(ctx context.Context, owner, after uuid.UUID) ([]uuid.UUID, error) {
	return repository.definitionIDs(ctx, after, segmentrow.UserPidEQ(owner))
}

// GlobalDefinitionIDs pages the intentionally shared catalog for overall publication.
func (repository *Repository) GlobalDefinitionIDs(ctx context.Context, after uuid.UUID) ([]uuid.UUID, error) {
	return repository.definitionIDs(ctx, after)
}

func (repository *Repository) definitionIDs(ctx context.Context, after uuid.UUID, scope ...predicate.Segment) ([]uuid.UUID, error) {
	return repository.client.Segment.Query().Where(segmentrow.IDGT(after)).Where(scope...).Order(segmentrow.ByID()).Limit(25).IDs(ctx)
}

// Keep full sensor rows beside the accepted route for measurement after matching.
type matchingInput struct {
	sport        activity.Sport
	observations []segment.Observation
	samples      []activity.Sample
	decisions    []recording.SampleDecision
}
