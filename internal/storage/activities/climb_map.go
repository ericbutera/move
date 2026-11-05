package activities

import "github.com/ericbutera/move/internal/activity"

func (projection climbProjection) mapDisplay() activity.Route {
	parts, points := 0, 0
	for _, climb := range projection.climbs {
		parts += climb.sourcePartCount
		points += climb.sourcePointCount
	}

	return activity.NewRouteDisplay(parts, points)
}
