package interceptor

import (
	"context"

	"github.com/markgredasov/viewcode-platform/logger"
	grpcerrs "github.com/markgredasov/viewcode-platform/server/grpc/errors"
	"google.golang.org/grpc/status"
)

func ErrorMapping() Interceptor {
	return func(ctx context.Context, info CallInfo, next func(context.Context) error) error {
		err := next(ctx)
		if err == nil {
			return nil
		}

		st := grpcerrs.ToStatus(err)

		if grpcerrs.IsServerFault(status.Code(st)) {
			logger.From(ctx).ErrorContext(ctx, "request failed", logger.Err(err))
		}

		return st
	}
}
