package ingestion

import (
	"context"
	"path"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

type ReplacementOutputs interface {
	ReplacementSource(context.Context, uuid.UUID, uuid.UUID) (activity.Replacement, error)
	Replace(context.Context, activity.Recording, activity.Reference, activity.Reference) error
}

func (steps *Activities) CreateReplacementSamples(ctx context.Context,
	replacement activity.Replacement,
) (string, error) {
	decode, err := sampleDecoder(ctx, extension(replacement.Source))
	if err != nil {
		return "", contentError(err)
	}

	value, err := steps.decode(ctx, replacement.Source, decode)
	if err != nil {
		return "", err
	}

	value.SnapshotID = replacement.RecordingID
	id, err := steps.Recordings.CreateSamples(ctx, value)

	return id, contentError(err)
}

func (steps *Activities) SaveReplacementActivity(ctx context.Context, replacement activity.Replacement,
	id string,
) (activity.Reference, error) {
	value, reference, err := steps.Recordings.Summary(ctx, replacement.Source, id)
	if err != nil {
		return activity.Reference{}, contentError(err)
	}

	err = steps.Replacements.Replace(ctx, value, reference, replacement.Expected)

	return reference, contentError(err)
}

func extension(source activity.Import) string { return path.Ext(source.RawActivity) }
