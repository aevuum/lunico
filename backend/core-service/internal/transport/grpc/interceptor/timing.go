package interceptor

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const ResponseTimeTrailer = "x-response-time-ms"

func Timing(log *slog.Logger, slowThreshold time.Duration) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		elapsed := time.Since(start)

		_ = grpc.SetTrailer(ctx, metadata.Pairs(ResponseTimeTrailer, strconv.FormatFloat(milliseconds(elapsed), 'f', 3, 64)))
		if slowThreshold > 0 && elapsed > slowThreshold {
			log.WarnContext(ctx, "slow grpc request",
				"method", info.FullMethod,
				"duration_ms", milliseconds(elapsed),
				"threshold_ms", milliseconds(slowThreshold))
		}
		return resp, err
	}
}
