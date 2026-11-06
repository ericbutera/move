package segmentviews

import (
	"fmt"
	"strings"

	"github.com/ericbutera/move/internal/api/models"
)

// Page indexed serving facts before resolving activity titles and related results.
// The final ordering touches at most 25 rows, independent of history size.
func pagedEffortsQuery(sort models.SegmentEffortSort, filter string, offsetParameter int) string {
	table, key, order := effortPageSource(sort)

	columns := "e." + key + ",e.started_at,e.started_at_ns"
	if sort == models.SegmentSortFastest {
		columns += ",e.rank"
	}

	page := "WITH effort_page AS MATERIALIZED (SELECT " + columns + " FROM " + table + " e" + filter +
		" ORDER BY " + order + fmt.Sprintf(" LIMIT 25 OFFSET $%d)", offsetParameter)
	from := strings.Replace(attemptsFrom, " FROM segment_efforts e",
		" FROM effort_page p JOIN segment_efforts e ON e.id=p."+key, 1)

	return page + " SELECT " + attemptColumns + from + " ORDER BY " + strings.ReplaceAll(order, "e.", "p.")
}

func effortPageSource(sort models.SegmentEffortSort) (table, key, order string) {
	switch sort {
	case models.SegmentSortFastest:
		return "segment_standings", "effort_id", "e.rank,e.started_at,e.started_at_ns,e.effort_id"
	case models.SegmentSortAwards:
		return "segment_awards", "effort_id", "e.started_at DESC NULLS LAST,e.started_at_ns DESC,e.effort_id"
	default:
		return "segment_efforts", "id", "e.started_at DESC NULLS LAST,e.started_at_ns DESC,e.id"
	}
}
