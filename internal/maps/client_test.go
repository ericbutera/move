package maps_test

import (
	"context"
	"net"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/maps"
	mapsv1 "github.com/ericbutera/move/sdk/bike/maps/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

type snapshotServer struct {
	mapsv1.UnimplementedMapServiceServer

	request *mapsv1.RenderRequest
	token   string
	png     []byte
}

func (server *snapshotServer) Render(ctx context.Context,
	request *mapsv1.RenderRequest,
) (*mapsv1.RenderResponse, error) {
	server.request = request
	headers, _ := metadata.FromIncomingContext(ctx)
	server.token = headers.Get("authorization")[0]

	return &mapsv1.RenderResponse{Png: server.png}, nil
}

func snapshotClient(t *testing.T, snapshot *snapshotServer) *maps.Client {
	t.Helper()

	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	mapsv1.RegisterMapServiceServer(server, snapshot)

	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()

	client, err := maps.New("passthrough:///maps", "fixture-token", grpc.WithContextDialer(
		func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, client.Close())
		server.GracefulStop()
		require.NoError(t, <-stopped)
	})

	return client
}

func TestSnapshotClientSendsAllPartsAndTheme(t *testing.T) {
	t.Parallel()

	snapshot := &snapshotServer{png: []byte("\x89PNG\r\n\x1a\nfixture")}
	client := snapshotClient(t, snapshot)
	parts := []activity.RoutePart{
		{Points: []activity.Coordinate{{Latitude: 40}, {Latitude: 40.01}}},
		{Points: []activity.Coordinate{{Latitude: 41}, {Latitude: 41.01}}},
	}
	image, err := client.Render(t.Context(), parts, "dark")
	require.NoError(t, err)
	require.Equal(t, snapshot.png, image)
	require.Empty(t, snapshot.request.GetPoints())
	require.Len(t, snapshot.request.GetParts(), 2)
	require.InDelta(t, 41.0, snapshot.request.GetParts()[1].GetPoints()[0].GetLatitude(), 1e-9)
	require.Equal(t, "dark", snapshot.request.GetTheme())
	require.Equal(t, "full", snapshot.request.GetVariant())
	require.Equal(t, uint32(2), snapshot.request.GetDpr())
	require.Equal(t, "Bearer fixture-token", snapshot.token)
}

func TestSnapshotClientRejectsInvalidImage(t *testing.T) {
	t.Parallel()
	client := snapshotClient(t, &snapshotServer{png: []byte("invalid")})
	_, err := client.Render(t.Context(), nil, "light")
	require.ErrorIs(t, err, maps.ErrInvalidImage)
}
