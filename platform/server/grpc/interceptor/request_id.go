package interceptor

import (
	"context"
	"uuid"

	"github.com/markgredasov/viewcode-platform/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const RequestIDHeader = "x-request-id"

type key string

var requestIDKey key = "requestID"

func RequestID() Interceptor {
	return func(ctx context.Context, info CallInfo, next func(context.Context) error) error {
		id := ""

		if vals := metadata.ValueFromIncomingContext(ctx, RequestIDHeader); len(vals) > 0 && validRequestID(vals[0]) {
			id = vals[0]
		}

		if id == "" {
			id = uuid.New().String()
		}

		ctx = WithRequestID(ctx, id)

		err := grpc.SetHeader(ctx, metadata.Pairs(RequestIDHeader, id))
		if err != nil {
			logger.From(ctx).Error("set requestID header", logger.Err(err))
		}

		return next(ctx)
	}
}

func validRequestID(id string) bool {
	if _, err := uuid.Parse(id); err != nil {
		return false
	}
	return true
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestIDFromCtx(ctx context.Context) string {
	id, ok := ctx.Value(requestIDKey).(string)
	if !ok {
		panic("no requestID in context")
	}
	return id
}
