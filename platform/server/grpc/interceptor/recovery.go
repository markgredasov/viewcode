package interceptor

import (
	"context"
	"fmt"
	"runtime/debug"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-platform/logger"
)

func Recovery() Interceptor {
	return func(ctx context.Context, info CallInfo, next func(context.Context) error) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.From(ctx).ErrorContext(
					ctx,
					"panic recovered",
					logger.String("panic", fmt.Sprint(r)),
					logger.String("stack", string(debug.Stack())),
				)

				err = errs.Internal("panic", fmt.Errorf("%v", r))
			}
		}()

		return next(ctx)
	}
}
