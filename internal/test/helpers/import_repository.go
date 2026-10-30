package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/imports"
	"github.com/ericbutera/move/internal/test/fixtures"
)

// ImportRepositoryTest seeds one owner and provides repository-only fixtures, without parsing files or serving HTTP.
type ImportRepositoryTest struct {
	Client     *ent.Client
	Owner      *ent.User
	Factory    *fixtures.Factory
	Repository *imports.Repository
}

func NewImportRepositoryTest(tb testing.TB) *ImportRepositoryTest {
	tb.Helper()
	connection := Database(tb)
	owner := ImportOwner(tb, connection.Client, fixtures.DefaultSeed+100)

	return &ImportRepositoryTest{
		Client: connection.Client, Owner: owner, Factory: fixtures.New(fixtures.DefaultSeed + 100),
		Repository: imports.NewRepository(connection.Client),
	}
}

// Publication retains a fresh synthetic source; it does not execute an import or save a decision.
func (setup *ImportRepositoryTest) Publication(
	tb testing.TB, options ...fixtures.ImportMetadataOption,
) importer.Publication {
	tb.Helper()

	fixture := setup.Factory.ImportRecord(fixtures.WithActivityOwner(setup.Owner.Pid))
	SaveRecordingSource(tb, setup.Client, fixture.Source)

	return importer.Publication{
		Command:  importer.NewCommand(setup.Owner.Pid, fixture.Source.ID, false),
		Metadata: setup.Factory.ImportMetadata(options...),
	}
}

// SavedImport inserts fixture rows directly, keeping prior publication out of a query/decision test's setup.
func (setup *ImportRepositoryTest) SavedImport(
	tb testing.TB, options ...fixtures.ActivityOption,
) fixtures.ImportRecord {
	tb.Helper()

	options = append([]fixtures.ActivityOption{fixtures.WithActivityOwner(setup.Owner.Pid)}, options...)
	fixture := setup.Factory.ImportRecord(options...)
	SaveImportRecord(tb, setup.Client, fixture)

	return fixture
}
