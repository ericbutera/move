package archive

import (
	"context"
	"encoding/json"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"gocloud.dev/gcerrors"
)

// MaxHeartbeatBytes is the encoded JSON budget for one extraction heartbeat.
const MaxHeartbeatBytes = 2 * 1024

// CheckpointReference is the complete new heartbeat body. All growing state is in State's object.
type CheckpointReference struct {
	Version int                      `json:"version"`
	State   activity.ObjectReference `json:"state"`
}

func (reference CheckpointReference) validate() error {
	if reference.Version != 2 || reference.State.URI == "" || reference.State.SHA256 == "" {
		return Invalid("invalid checkpoint reference")
	}

	data, err := json.Marshal(reference)
	if err != nil {
		return err
	}

	if len(data) > MaxHeartbeatBytes {
		return Invalid("checkpoint heartbeat exceeds its byte budget")
	}

	return nil
}

// SaveCheckpoint publishes a complete immutable snapshot before its reference can be heartbeated.
func (extractor *Extractor) SaveCheckpoint(ctx context.Context, source activity.Import,
	provider activity.Provider, checkpoint Checkpoint,
) (CheckpointReference, error) {
	if err := checkpoint.validate(source, provider); err != nil {
		return CheckpointReference{}, err
	}

	object, err := extractor.objects.WriteArtifact(ctx, source.UserID, "checkpoint.json", func(writer io.Writer) error {
		return json.NewEncoder(writer).Encode(checkpoint)
	})
	if err != nil {
		return CheckpointReference{}, err
	}

	reference := CheckpointReference{Version: 2, State: object}

	return reference, reference.validate()
}

// ReadCheckpoint verifies ownership and object integrity, then binds the snapshot to this source/provider.
func (extractor *Extractor) ReadCheckpoint(ctx context.Context, source activity.Import,
	provider activity.Provider, reference CheckpointReference,
) (Checkpoint, error) {
	if reference.Version == 0 && reference.State == (activity.ObjectReference{}) {
		return Checkpoint{Version: 1, Owner: source.UserID, ArchiveSHA256: source.SHA256, Provider: provider}, nil
	}

	if err := reference.validate(); err != nil {
		return Checkpoint{}, err
	}

	data, err := extractor.objects.ReadArtifact(ctx, source.UserID, reference.State)
	if gcerrors.Code(err) == gcerrors.NotFound {
		return Checkpoint{}, Invalid("checkpoint object is unavailable")
	}

	if err != nil {
		return Checkpoint{}, err
	}

	var checkpoint Checkpoint
	if err := json.Unmarshal(data, &checkpoint); err != nil {
		return checkpoint, Invalid("corrupt checkpoint object")
	}

	return checkpoint, checkpoint.validate(source, provider)
}
