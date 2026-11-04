// Package maps calls the internal snapshot worker; browser reads never render images.
package maps

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	mapsv1 "github.com/ericbutera/move/sdk/maps/bike/maps/v1"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

var ErrInvalidImage = errors.New("snapshot worker returned an invalid image")

type Client struct {
	connection *grpc.ClientConn
	token      string
}

func New(address, token string) (*Client, error) {
	if address == "" {
		return &Client{}, nil
	}

	connection, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()))
	if err != nil {
		return nil, err
	}

	return &Client{connection: connection, token: token}, nil
}

func (client *Client) Close() error {
	if client.connection == nil {
		return nil
	}

	return client.connection.Close()
}

func (client *Client) Enabled() bool { return client.connection != nil }

func (client *Client) Render(ctx context.Context, points []activity.Coordinate, theme string) ([]byte, error) {
	route := make([]*mapsv1.RoutePoint, 0, len(points))
	for _, point := range points {
		route = append(route, &mapsv1.RoutePoint{Latitude: point.Latitude, Longitude: point.Longitude})
	}

	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+client.token)

	response, err := mapsv1.NewMapServiceClient(client.connection).Render(ctx, &mapsv1.RenderMapRequest{
		Points: route, Theme: theme, Variant: "thumbnail", Dpr: 2,
	}, grpc.MaxCallRecvMsgSize(2_000_000))
	if err != nil {
		return nil, err
	}

	png := response.GetPng()
	if len(png) < 8 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
		return nil, ErrInvalidImage
	}

	return png, nil
}
