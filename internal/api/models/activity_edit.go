package models

import (
	"errors"
	"slices"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

var ErrInvalidActivityEdit = errors.New("provide a valid activity change")

// ActivityPatch contains user edits only; source measurements remain immutable.
type ActivityPatch struct {
	Title        *string        `json:"title,omitempty"         minLength:"1"        maxLength:"255"`
	Sport        *SportFilter   `json:"sport,omitempty"`
	ActivityType *activity.Type `json:"activity_type,omitempty" enum:"training,race"`
	LocationName *string        `json:"location_name,omitempty" maxLength:"255"`
	Description  *string        `json:"description,omitempty"   maxLength:"10000"`
	PrivateNotes *string        `json:"private_notes,omitempty" maxLength:"10000"`
	GearName     *string        `json:"gear_name,omitempty"     maxLength:"255"`
}

type UpdateActivityRequest struct {
	ID   uuid.UUID `path:"id"`
	Body ActivityPatch
}

func (request UpdateActivityRequest) Prepare() (UpdateActivityRequest, error) {
	patch := &request.Body

	texts := []*string{patch.Title, patch.LocationName, patch.Description, patch.PrivateNotes, patch.GearName}
	for _, text := range texts {
		if text != nil {
			*text = strings.TrimSpace(*text)
		}
	}

	if patch.Title != nil && *patch.Title == "" {
		return request, ErrInvalidActivityEdit
	}

	if patch.Sport != nil && !slices.Contains(activity.Sports(), activity.Sport(*patch.Sport)) {
		return request, activity.ErrInvalidSport
	}

	if patch.ActivityType != nil && *patch.ActivityType != activity.Training && *patch.ActivityType != activity.Race {
		return request, ErrInvalidActivityEdit
	}

	if *patch == (ActivityPatch{}) {
		return request, ErrInvalidActivityEdit
	}

	return request, nil
}
