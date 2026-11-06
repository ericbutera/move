package segments

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
)

func (repository *Repository) Replace(_ context.Context, _ segment.Reference, _ segment.Definition) error {
	return segment.ErrImmutable
}
