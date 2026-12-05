package interceptor

import (
	"context"

	"google.golang.org/grpc"
)

type CallInfo struct {
	FullMethod string
	IsStream   bool
}

type Interceptor func(ctx context.Context, info CallInfo, next func(context.Context) error) error

func Unary(in Interceptor) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		var resp any

		err := in(ctx, CallInfo{FullMethod: info.FullMethod}, func(ctx context.Context) error {
			var hErr error
			resp, hErr = handler(ctx, req)
			return hErr
		})
		if err != nil {
			return nil, err
		}

		return resp, nil
	}
}

func Stream(in Interceptor) grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		cInfo := CallInfo{FullMethod: info.FullMethod, IsStream: true}

		return in(ss.Context(), cInfo, func(ctx context.Context) error {
			return handler(srv, ss)
		})
	}
}

func Chain(ins ...Interceptor) []grpc.ServerOption {
	unary := make([]grpc.UnaryServerInterceptor, 0, len(ins))
	stream := make([]grpc.StreamServerInterceptor, 0, len(ins))

	for _, in := range ins {
		unary = append(unary, Unary(in))
		stream = append(stream, Stream(in))
	}

	return []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(unary...),
		grpc.ChainStreamInterceptor(stream...),
	}
}
