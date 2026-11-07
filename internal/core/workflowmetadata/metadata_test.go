package workflowmetadata_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/core/workflowmetadata"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/operatorservice/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"google.golang.org/grpc"
)

func TestRootMetadataIsSafeBeforeIndexesAreConfigured(t *testing.T) {
	t.Parallel()

	owner := workflowmetadata.Owner{UserID: uuid.New(), Provider: "strava"}
	options := client.StartWorkflowOptions{ID: "unchanged", Memo: map[string]any{"existing": "preserved"}}
	workflowmetadata.Apply(&options, false, owner)
	require.Equal(t, "unchanged", options.ID)
	require.Equal(t, "preserved", options.Memo["existing"])
	require.Equal(t, owner.UserID.String(), options.Memo["MoveUserId"])
	require.Empty(t, options.TypedSearchAttributes.GetUntypedValues())

	workflowmetadata.Apply(&options, true, owner)
	id, ok := options.TypedSearchAttributes.GetKeyword(temporal.NewSearchAttributeKeyKeyword("MoveUserId"))
	require.True(t, ok)
	require.Equal(t, owner.UserID.String(), id)

	provider, ok := options.TypedSearchAttributes.GetKeyword(temporal.NewSearchAttributeKeyKeyword("MoveProvider"))
	require.True(t, ok)
	require.Equal(t, "strava", provider)
}

type operator struct {
	operatorservice.OperatorServiceClient

	attributes map[string]enums.IndexedValueType
	added      *operatorservice.AddSearchAttributesRequest
}

func (service *operator) ListSearchAttributes(context.Context, *operatorservice.ListSearchAttributesRequest, ...grpc.CallOption) (*operatorservice.ListSearchAttributesResponse, error) {
	return &operatorservice.ListSearchAttributesResponse{CustomAttributes: service.attributes}, nil
}

func (service *operator) AddSearchAttributes(_ context.Context, request *operatorservice.AddSearchAttributesRequest, _ ...grpc.CallOption) (*operatorservice.AddSearchAttributesResponse, error) {
	service.added = request

	return &operatorservice.AddSearchAttributesResponse{}, nil
}

func TestRegisterAddsOnlyMissingKeywordIndexes(t *testing.T) {
	t.Parallel()

	connection := &operator{attributes: map[string]enums.IndexedValueType{"MoveUserId": enums.INDEXED_VALUE_TYPE_KEYWORD}}
	require.NoError(t, workflowmetadata.Register(t.Context(), connection, "move"))
	require.Equal(t, "move", connection.added.GetNamespace())
	require.Equal(t, map[string]enums.IndexedValueType{"MoveProvider": enums.INDEXED_VALUE_TYPE_KEYWORD}, connection.added.GetSearchAttributes())

	connection.attributes["MoveProvider"] = enums.INDEXED_VALUE_TYPE_KEYWORD
	connection.added = nil
	require.NoError(t, workflowmetadata.Register(t.Context(), connection, "move"))
	require.Nil(t, connection.added)

	connection.attributes["MoveProvider"] = enums.INDEXED_VALUE_TYPE_TEXT
	require.ErrorContains(t, workflowmetadata.Register(t.Context(), connection, "move"), "must be a Keyword")
}
