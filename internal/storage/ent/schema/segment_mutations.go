package schema

import (
	"entgo.io/ent"
	"github.com/ericbutera/move/internal/storage/segmentpolicy"
)

func (Segment) Hooks() []ent.Hook {
	return []ent.Hook{segmentpolicy.ImmutableDefinition}
}
