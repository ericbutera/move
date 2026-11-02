// Package fixtures loads the committed, owner-approved recording integration fixtures.
package fixtures

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Files returns every fixture in the group and rejects unlisted fixture additions.
func Files(t *testing.T, group string) []Fixture {
	t.Helper()

	root := directory(t)
	data, err := os.ReadFile(filepath.Join(root, "recordings.json"))
	require.NoError(t, err)

	var fixtures []Fixture
	require.NoError(t, json.Unmarshal(data, &fixtures))

	expected := map[string]bool{}

	var selected []Fixture

	for _, fixture := range fixtures {
		require.False(t, expected[fixture.File], "duplicate fixture %s", fixture.File)

		expected[fixture.File] = true

		if strings.HasPrefix(fixture.File, group+"/") {
			selected = append(selected, fixture)
		}
	}

	entries, err := fs.ReadDir(os.DirFS(root), group)
	require.NoError(t, err)

	count := 0

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		require.True(t, expected[group+"/"+entry.Name()], "fixture requires reviewed source facts: %s", entry.Name())

		count++
	}

	require.Len(t, selected, count)
	require.NotEmpty(t, selected)

	return selected
}

// Read verifies the original's exact size/hash before the production path consumes it.
func Read(t *testing.T, fixture Fixture) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(directory(t), filepath.FromSlash(fixture.File)))
	require.NoError(t, err)
	require.Len(t, data, fixture.Bytes)

	digest := sha256.Sum256(data)
	require.Equal(t, fixture.SHA256, hex.EncodeToString(digest[:]))

	return data
}

func directory(t *testing.T) string {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	require.True(t, ok)

	return filepath.Join(filepath.Dir(filename), "../../../data")
}
