package interceptor

import (
	"context"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"google.golang.org/grpc"
)

type validator interface {
	Validate() error
}

func Validate() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if v, ok := req.(validator); ok {
			if err := v.Validate(); err != nil {
				return nil, errs.InvalidArgument(err.Error())
			}
		}

		return handler(ctx, req)
	}
}
