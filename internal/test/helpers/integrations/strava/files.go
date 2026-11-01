// Package strava provides mocked boundaries for Strava activity imports.
package strava

import (
	"context"
	"testing"
	"time"

	integration "github.com/ericbutera/move/internal/integrations/strava/files"
	fixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"
)

type FileClientMock struct{ mock.Mock }

func (client *FileClientMock) ReadSource(
	ctx context.Context, request *stravav1.ReadSourceRequest, _ ...grpc.CallOption,
) (*stravav1.ReadSourceResponse, error) {
	values := client.Called(ctx, request)

	return mockhelpers.Argument[*stravav1.ReadSourceResponse](values, 0), values.Error(1)
}

type FileClientTest struct {
	Client *FileClientMock
	Reader *integration.Client
	UserID uuid.UUID
	File   *stravav1.RetainedSource
	Data   []byte
}

func NewFileClientTest(tb testing.TB) *FileClientTest {
	tb.Helper()

	client := new(FileClientMock)
	mockhelpers.Register(tb, &client.Mock)

	data := []byte(`{"id":7001}`)

	return &FileClientTest{
		Client: client, Reader: integration.NewClient(client, time.Second), Data: data,
		UserID: uuid.MustParse("00000000-0000-4000-8000-000000000001"),
		File:   fixtures.New(fixtures.DefaultSeed).ActivityFile(data),
	}
}

func (setup *FileClientTest) ExpectPage(offset, next int) {
	setup.Client.On("ReadSource", mock.Anything, &stravav1.ReadSourceRequest{
		OwnerId: setup.UserID.String(), SourceId: setup.File.GetSourceId(), Offset: uint64(offset), Limit: 64 << 10,
	}).Return(&stravav1.ReadSourceResponse{
		Source: setup.File, Data: setup.Data[offset:next], NextOffset: uint64(next), Eof: next == len(setup.Data),
	}, nil).Once()
}
