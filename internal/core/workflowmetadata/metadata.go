// Package workflowmetadata attaches opaque ownership metadata to new root executions.
package workflowmetadata

import (
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

type Owner struct {
	UserID   uuid.UUID
	Provider string
}

func Apply(options *client.StartWorkflowOptions, indexed bool, owner Owner) {
	if options.Memo == nil {
		options.Memo = map[string]any{}
	}

	options.Memo["MoveUserId"] = owner.UserID.String()
	if owner.Provider != "" {
		options.Memo["MoveProvider"] = owner.Provider
	}

	if !indexed {
		return
	}

	options.TypedSearchAttributes = temporal.NewSearchAttributes(
		temporal.NewSearchAttributeKeyKeyword("MoveUserId").ValueSet(owner.UserID.String()),
	)
	if owner.Provider != "" {
		options.TypedSearchAttributes = temporal.NewSearchAttributes(options.TypedSearchAttributes.Copy(),
			temporal.NewSearchAttributeKeyKeyword("MoveProvider").ValueSet(owner.Provider))
	}
}
