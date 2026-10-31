package models

import (
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type ActivityType activitytypes.Type

func (ActivityType) Schema(_ huma.Registry) *huma.Schema {
	values := append(activitytypes.NewRegistry().Supported(), activitytypes.Unknown)

	return &huma.Schema{Type: "string", Enum: lo.Map(values, func(value activitytypes.Type, _ int) any {
		return string(value)
	})}
}

type Activity struct {
	ID       uuid.UUID    `json:"id"       example:"00000000-0000-4000-8000-000000000001" format:"uuid"`
	Title    string       `json:"title"    example:"Morning trail ride"                   doc:"Saved activity title."`
	Start    time.Time    `json:"start"    example:"2026-10-30T07:30:00Z"                 doc:"Activity start in UTC."`
	Location string       `json:"location" example:"Portland, Oregon"                     doc:"Empty when unavailable."`
	Type     ActivityType `json:"type"     example:"mountain_bike"                        doc:"Move activity type."`
}

type ActivitiesRequest struct {
	CursorRequest[activities.Cursor]

	ActivityType ActivityType `query:"activity_type" doc:"Canonical activity type." example:"mountain_bike"`
}

func (input *ActivitiesRequest) Query() activities.ActivityQuery {
	return activities.ActivityQuery{
		CursorParams: input.Params(),
		Filters:      activities.ActivityFilters{ActivityType: activitytypes.Type(input.ActivityType)},
	}
}

type ActivitiesResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
	Body         pagination.CursorPage[Activity]
}

func NewActivity(row activities.Activity) Activity {
	return Activity{ID: row.ID, Title: row.Title, Start: row.Start, Location: row.Location, Type: ActivityType(row.Type)}
}
