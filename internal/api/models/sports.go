package models

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/activity"
)

// SportFilter supplies the canonical domain vocabulary to the generated HTTP contract.
type SportFilter string

func (SportFilter) Schema(huma.Registry) *huma.Schema {
	supported := activity.Sports()
	values := make([]any, 0, len(supported))

	for _, sport := range supported {
		values = append(values, string(sport))
	}

	return &huma.Schema{Type: "string", Enum: values}
}
