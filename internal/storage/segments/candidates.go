package segments

import (
	"context"
	"math"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/predicate"
	"github.com/ericbutera/move/internal/storage/spatial"
	"github.com/google/uuid"
)

// This deliberately coarse kilometre padding only excludes geographically remote
// recordings. The pure matcher owns every actual traversal decision.
type candidateBounds struct {
	west, south, east, north float64
}

func boundsFor(points []segment.Point) candidateBounds {
	bounds := candidateBounds{west: 180, south: 90, east: -180, north: -90}
	for _, point := range points {
		bounds.west = math.Min(bounds.west, point.Longitude)
		bounds.east = math.Max(bounds.east, point.Longitude)
		bounds.south = math.Min(bounds.south, point.Latitude)
		bounds.north = math.Max(bounds.north, point.Latitude)
	}

	const latitudePadding = 0.01

	latitude := math.Min(90, math.Max(math.Abs(bounds.south), math.Abs(bounds.north))+latitudePadding)
	longitudePadding := math.Min(360, latitudePadding/math.Cos(latitude*math.Pi/180))
	bounds.south = math.Max(-90, bounds.south-latitudePadding)
	bounds.north = math.Min(90, bounds.north+latitudePadding)
	bounds.west -= longitudePadding
	bounds.east += longitudePadding
	// A wrapped envelope must be conservative on both sides of the date line.
	if bounds.west < -180 || bounds.east > 180 {
		bounds.west, bounds.east = -180, 180
	}

	return bounds
}

func nearbyRoute(selector *sql.Selector, bounds candidateBounds) *sql.Predicate {
	routes := sql.Table("route_parts").As("candidate_routes")

	return sql.Exists(sql.Select(routes.C("recording_id")).From(routes).Where(sql.And(
		sql.ColumnsEQ(routes.C("recording_id"), selector.C(activityrow.FieldRecordingID)),
		sql.P(func(builder *sql.Builder) {
			builder.Ident(routes.C("route")).WriteString(" && ST_MakeEnvelope(").Args(bounds.west, bounds.south, bounds.east, bounds.north, spatial.SRIDWGS84).WriteByte(')')
		}),
	)))
}

// Existing positive facts remain candidates even if geometry is now remote, so
// an explicit rebuild can remove stale matches. Missing completion facts also
// remain candidates: a new definition must publish zero results for distant rides.
func matchingCandidate(id uuid.UUID, bounds candidateBounds) predicate.Activity {
	return func(selector *sql.Selector) {
		results := sql.Table("segment_match_results").As("candidate_results")
		global := sql.Table("segment_global_matches").As("candidate_global")
		completion := sql.Select(results.C("recording_id")).From(results).Where(sql.And(
			sql.ColumnsEQ(results.C("recording_id"), selector.C(activityrow.FieldRecordingID)), sql.EQ(results.C("segment_id"), id)))
		published := sql.Select(global.C("recording_id")).From(global).Where(sql.And(
			sql.ColumnsEQ(global.C("recording_id"), selector.C(activityrow.FieldRecordingID)), sql.EQ(global.C("segment_id"), id)))
		positive := sql.Select(results.C("recording_id")).From(results).Where(sql.And(
			sql.ColumnsEQ(results.C("recording_id"), selector.C(activityrow.FieldRecordingID)), sql.EQ(results.C("segment_id"), id), sql.GT(results.C("effort_count"), 0)))
		globalEfforts := sql.Table("segment_global_efforts").As("candidate_efforts")
		globalPositive := sql.Select(globalEfforts.C("recording_id")).From(globalEfforts).Where(sql.And(
			sql.ColumnsEQ(globalEfforts.C("recording_id"), selector.C(activityrow.FieldRecordingID)), sql.EQ(globalEfforts.C("segment_id"), id)))
		selector.Where(sql.Or(nearbyRoute(selector, bounds), sql.Not(sql.Exists(completion)), sql.Not(sql.Exists(published)), sql.Exists(positive), sql.Exists(globalPositive)))
	}
}

func (repository *Repository) matchingInputForDefinition(ctx context.Context, reference activity.Reference, points []segment.Point) (matchingInput, error) {
	selected, err := selectedActivity(ctx, repository.client, reference)
	if err != nil {
		return matchingInput{}, err
	}

	nearby, err := repository.client.Activity.Query().Where(activityrow.IDEQ(reference.ID), func(selector *sql.Selector) {
		selector.Where(nearbyRoute(selector, boundsFor(points)))
	}).Exist(ctx)
	if err != nil || !nearby {
		return matchingInput{sport: selected.Sport}, err
	}

	return repository.matchingInput(ctx, reference)
}
