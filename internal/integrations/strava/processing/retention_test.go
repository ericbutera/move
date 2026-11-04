package processing_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/ericbutera/move/internal/integrations/strava/processing"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type chunkClient struct {
	gatewayv1.RetainedSourceServiceClient

	source  *gatewayv1.RetainedSource
	data    []byte
	corrupt bool
	calls   int
}

func (client *chunkClient) ReadSource(_ context.Context,
	request *gatewayv1.ReadSourceRequest,
	_ ...grpc.CallOption) (*gatewayv1.ReadSourceResponse,
	error,
) {
	client.calls++
	offset := request.GetOffset()
	next := min(offset+3, uint64(len(client.data)))

	response := &gatewayv1.ReadSourceResponse{
		Source:     client.source,
		Data:       client.data[offset:next],
		NextOffset: next,
		Eof:        next == uint64(len(client.data)),
	}
	if client.corrupt {
		response.NextOffset++
	}

	return response, nil
}

func TestRetainedSourceVerifiesChunksAndHash(t *testing.T) {
	t.Parallel()

	data := []byte("fixture source")
	hash := sha256.Sum256(data)
	reference := &gatewayv1.RetainedSource{
		SourceId:   "fixture",
		ByteLength: uint64(len(data)),
		Sha256:     hex.EncodeToString(hash[:]),
	}
	client := &chunkClient{source: reference, data: data}
	steps := &processing.Activities{Sources: client}
	result, err := steps.ReadSource(t.Context(), "owner", reference)
	require.NoError(t, err)
	require.Equal(t, data, result)
	require.Greater(t, client.calls, 1)
}

func TestRetainedSourceRejectsSkippedOffsets(t *testing.T) {
	t.Parallel()

	client := &chunkClient{source: &gatewayv1.RetainedSource{ByteLength: 3}, data: []byte("abc"), corrupt: true}
	steps := &processing.Activities{Sources: client}
	_, err := steps.ReadSource(t.Context(), "owner", client.source)
	require.Error(t, err)
}
