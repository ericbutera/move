package segments

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
)

func (repository *Repository) Delete(_ context.Context, _ segment.Reference) error {
	return segment.ErrImmutable
}
