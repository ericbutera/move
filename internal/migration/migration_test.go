package migration_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigrationVersionsAreUniqueAcrossCombinedFeatures(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir("migrations")
	require.NoError(t, err)

	versions := map[string]string{}

	for _, entry := range entries {
		version, _, ok := strings.Cut(entry.Name(), "_")
		require.True(t, ok)
		require.Empty(t, versions[version], "duplicate version %s: %s and %s", version, versions[version], entry.Name())
		versions[version] = entry.Name()
	}
}
