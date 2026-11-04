package grpctransport

import (
	"context"
	"time"

	mapsv1 "github.com/ericbutera/move/sdk/bike/maps/v1"
	"github.com/ericbutera/move/workers/maps/auth"
	"github.com/ericbutera/move/workers/maps/observability"
	"github.com/ericbutera/move/workers/maps/render"
	"github.com/samber/lo"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc/filters"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Server struct {
	mapsv1.UnimplementedMapServiceServer

	renderer *render.Renderer
	token    auth.Token
	metrics  *observability.Metrics
}

func New(renderer *render.Renderer, token auth.Token, metrics *observability.Metrics) *grpc.Server {
	server := grpc.NewServer(grpc.MaxRecvMsgSize(10_000_000), grpc.MaxSendMsgSize(20_000_000),
		grpc.StatsHandler(otelgrpc.NewServerHandler(otelgrpc.WithFilter(filters.Not(filters.HealthCheck())))))
	mapsv1.RegisterMapServiceServer(server, &Server{renderer: renderer, token: token, metrics: metrics})

	readiness := health.NewServer()
	readiness.SetServingStatus("bike.maps.v1.MapService", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(server, readiness)

	return server
}

func (s *Server) Render(ctx context.Context, input *mapsv1.RenderRequest) (response *mapsv1.RenderResponse, err error) {
	started := time.Now()

	defer func() {
		code := int(status.Code(err))
		s.metrics.GRPC(code, started)
		observability.Info(ctx, "Map render RPC completed", "rpc_method", mapsv1.MapService_Render_FullMethodName,
			"status_code", code, "duration_ms", time.Since(started).Milliseconds())
	}()

	md, _ := metadata.FromIncomingContext(ctx)
	if !s.token.Authorized(first(md.Get("authorization"))) {
		return nil, status.Error(codes.Unauthenticated, "Unauthorized")
	}

	request := decode(input)
	if err := request.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid map request")
	}

	result, err := s.renderer.Render(ctx, request)
	if err != nil {
		observability.Error(ctx, "gRPC map rendering failed", err, "grpc_render")

		return nil, status.Error(codes.Internal, "Map rendering failed")
	}

	return &mapsv1.RenderResponse{Png: result.PNG}, nil
}

func first(values []string) string {
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

func decode(input *mapsv1.RenderRequest) render.Request {
	request := render.Request{
		Theme: input.GetTheme(), Variant: input.GetVariant(), DPR: int(input.GetDpr()),
		Points: decodePoints(input.GetPoints()),
	}
	for _, part := range input.GetParts() {
		request.Parts = append(request.Parts, render.Part{Points: decodePoints(part.GetPoints())})
	}

	return request
}

func decodePoints(points []*mapsv1.RoutePoint) []render.Point {
	if len(points) == 0 {
		return nil
	}

	return lo.Map(points, func(p *mapsv1.RoutePoint, _ int) render.Point {
		return render.Point{Latitude: p.GetLatitude(), Longitude: p.GetLongitude()}
	})
}
