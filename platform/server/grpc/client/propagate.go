package grpcclient

import (
	"context"

	"github.com/markgredasov/viewcode-platform/server/grpc/interceptor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func Propagate() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		if id := interceptor.RequestIDFromCtx(ctx); id != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, interceptor.RequestIDHeader, id)
		}

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
