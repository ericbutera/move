package activities

import (
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
)

// replaceableRecording preserves user deletion and only advances the selected version.
func replaceableRecording(reference activity.Reference) *sql.Predicate {
	table := sql.Table(activityrow.Table)
	older := sql.Or(sql.LT(table.C(activityrow.FieldParserVersion), reference.ParserVersion),
		sql.And(sql.EQ(table.C(activityrow.FieldParserVersion), reference.ParserVersion),
			sql.LT(table.C(activityrow.FieldSchemaVersion), reference.SchemaVersion)))

	return sql.And(sql.IsNull(table.C(activityrow.FieldDeletedAt)), older)
}
