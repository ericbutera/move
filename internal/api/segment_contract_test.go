package api_test

import (
	"encoding/json"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api"
	"github.com/stretchr/testify/require"
)

func TestSegmentRequestExamplesAndSearchDescription(t *testing.T) {
	t.Parallel()

	document := api.OpenAPIDocument()
	list := document.Paths["/segments"].Get
	search := parameter(t, list, "search")
	require.Contains(t, search.Schema.Examples, "FMR")
	require.Equal(t, "Search names and filenames.", search.Description)
	limit, err := json.Marshal(parameter(t, list, "limit").Schema.Examples)
	require.NoError(t, err)
	require.JSONEq(t, "[25]", string(limit))
	require.Contains(t, parameter(t, list, "mode").Schema.Examples, "xc")
	require.Contains(t, parameter(t, document.Paths["/segments"].Post, "filename").Schema.Examples, "FMR.gpx")

	for _, operation := range []*huma.Operation{
		document.Paths["/segments/{id}"].Get, document.Paths["/segments/{id}"].Patch,
	} {
		require.Contains(t, parameter(t, operation, "id").Schema.Examples, "86bb733e-c946-47c1-a9d2-c70224f8c6dd")
	}

	patch := document.Components.Schemas.Map()["SegmentPatch"]
	require.Contains(t, patch.Properties["title"].Examples, "FMR")
	require.NotContains(t, patch.Properties, "mode")
	require.NotContains(t, patch.Properties, "starred")
	require.Nil(t, document.Paths["/segments/{id}"].Delete)
	require.NotContains(t, document.Paths, "/segments/{id}/builder-source")
}

func parameter(t *testing.T, operation *huma.Operation, name string) *huma.Param {
	t.Helper()

	for _, parameter := range operation.Parameters {
		if parameter.Name == name {
			return parameter
		}
	}

	t.Fatalf("missing parameter %s", name)

	return nil
}

func TestSegmentSplitSelectionContractAllowsMissingEffort(t *testing.T) {
	t.Parallel()

	document := api.OpenAPIDocument()
	selected := document.Components.Schemas.Map()["SegmentSplits"].Properties["selected"]

	require.Len(t, selected.AnyOf, 2)
	require.Equal(t, "#/components/schemas/SplitEffort", selected.AnyOf[0].Ref)
	require.Equal(t, huma.TypeNull, selected.AnyOf[1].Type)
}
