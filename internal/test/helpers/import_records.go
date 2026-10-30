package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/require"
)

func ActivityCreate(client *ent.Client, fixture *ent.Activity) *ent.ActivityCreate {
	return client.Activity.Create().SetID(fixture.ID).SetOwnerPid(fixture.OwnerPid).
		SetTitle(fixture.Title).SetStartAt(fixture.StartAt).SetLocation(fixture.Location).
		SetActivityType(fixture.ActivityType).SetCreatedAt(fixture.CreatedAt)
}

func SaveImportRecord(tb testing.TB, client *ent.Client, fixture fixtures.ImportRecord) {
	tb.Helper()
	SaveRecordingSource(tb, client, fixture.Source)
	require.NoError(tb, ActivityCreate(client, fixture.Activity).Exec(tb.Context()))
	require.NoError(tb, client.ActivityImport.Create().SetID(fixture.Activity.ID).
		SetOwnerPid(fixture.Activity.OwnerPid).SetSourceID(fixture.Source.ID).
		SetAllowDuplicates(false).SetStatus(importer.Imported).SetActivityID(fixture.Activity.ID).
		SetMetadata(fixture.Metadata).SetDuplicates([]importer.Duplicate{}).
		SetStartAt(fixture.Metadata.Start).SetEndAt(fixture.Metadata.End).Exec(tb.Context()))
}

func SaveActivities(tb testing.TB, client *ent.Client, rows []*ent.Activity) {
	tb.Helper()

	builders := make([]*ent.ActivityCreate, 0, len(rows))
	for _, row := range rows {
		builders = append(builders, ActivityCreate(client, row))
	}

	require.NoError(tb, client.Activity.CreateBulk(builders...).Exec(tb.Context()))
}

func SaveImportRecords(tb testing.TB, client *ent.Client, records []fixtures.ImportRecord) {
	tb.Helper()

	for _, record := range records {
		SaveImportRecord(tb, client, record)
	}
}

func SaveRecordingSource(tb testing.TB, client *ent.Client, source importer.Source) {
	tb.Helper()
	require.NoError(tb, client.RecordingSource.Create().SetID(source.ID).SetOwnerPid(source.OwnerID).
		SetFilename(source.Filename).SetSha256(source.SHA256).SetSize(source.Size).Exec(tb.Context()))
}
