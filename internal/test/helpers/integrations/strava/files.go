// Package strava provides mocked boundaries for Strava activity imports.
package strava

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activities"
	integration "github.com/ericbutera/move/internal/integrations/strava/files"
	"github.com/ericbutera/move/internal/test/fixtures"
	stravafixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type FileClient struct {
	Calls        int
	Data         []byte
	ActivityFile *stravav1.RetainedSource
	UserID       uuid.UUID
}

func (client *FileClient) ReadSource(
	_ context.Context, request *stravav1.ReadSourceRequest, _ ...grpc.CallOption,
) (*stravav1.ReadSourceResponse, error) {
	if request.GetOwnerId() != client.UserID.String() || request.GetSourceId() != client.ActivityFile.GetSourceId() {
		return nil, activities.ErrInvalidActivityFile
	}

	client.Calls++
	offset := int(request.GetOffset())
	next := min(offset+64, len(client.Data))

	return &stravav1.ReadSourceResponse{
		Source: client.ActivityFile, Data: bytes.Clone(client.Data[offset:next]),
		NextOffset: uint64(next), Eof: next == len(client.Data),
	}, nil
}

type FileClientTest struct {
	Client *FileClient
	Reader *integration.Client
}

func NewFileClientTest(tb testing.TB) *FileClientTest {
	tb.Helper()

	incoming := stravafixtures.New(fixtures.DefaultSeed).Delivery()
	client := &FileClient{
		Data: stravafixtures.ActivityBytes(false), ActivityFile: incoming.Files.GetActivity(),
		UserID: incoming.UserID,
	}

	return &FileClientTest{Client: client, Reader: integration.NewClient(client, time.Second)}
}
