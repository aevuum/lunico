package interceptor

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

const RequestIDHeader = "x-request-id"

func Logging(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)

		st := status.Convert(err)
		attrs := []any{
			"method", info.FullMethod,
			"code", st.Code().String(),
			"duration_ms", milliseconds(time.Since(start)),
		}
		if id := firstMetadataValue(ctx, RequestIDHeader); id != "" {
			attrs = append(attrs, "request_id", id)
		}
		if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
			attrs = append(attrs, "peer", p.Addr.String())
		}

		switch st.Code() {
		case codes.OK:
			log.InfoContext(ctx, "grpc request", attrs...)
		case codes.Internal, codes.Unknown, codes.DataLoss, codes.Unavailable:
			log.ErrorContext(ctx, "grpc request", append(attrs, "error", st.Message())...)
		default:
			log.WarnContext(ctx, "grpc request", append(attrs, "error", st.Message())...)
		}
		return resp, err
	}
}

func firstMetadataValue(ctx context.Context, key string) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	if values := md.Get(key); len(values) > 0 {
		return values[0]
	}
	return ""
}

func milliseconds(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}
