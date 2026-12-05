package interceptor

import (
	"context"
	"log/slog"
	"time"

	"github.com/markgredasov/viewcode-platform/logger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

func Logging(base *logger.Logger) Interceptor {
	return func(ctx context.Context, info CallInfo, next func(context.Context) error) error {
		start := time.Now()

		log := base.With(
			logger.String("request_id", RequestIDFromCtx(ctx)),
			logger.String("method", info.FullMethod),
		)

		if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
			log = log.With(logger.String("peer", p.Addr.String()))
		}

		err := next(logger.InCtx(ctx, log))
		code := status.Code(err)

		log.Log(
			ctx,
			accessLevel(code),
			"gRPC request finished",
			logger.String("code", code.String()),
			logger.Duration("duration", time.Since(start)),
		)

		return err
	}
}

func accessLevel(code codes.Code) slog.Level {
	switch {
	case code == codes.OK:
		return slog.LevelDebug
	case code == codes.Internal, code == codes.Unknown, code == codes.DataLoss:
		return slog.LevelError
	case code == codes.Unavailable, code == codes.DeadlineExceeded, code == codes.Unimplemented:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
