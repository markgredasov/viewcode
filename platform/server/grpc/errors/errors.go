package grpcerrs

import (
	"context"
	"errors"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var kindCodes = []struct {
	kind error
	code codes.Code
}{
	{errs.ErrInvalidArgument, codes.InvalidArgument},
	{errs.ErrNotFound, codes.NotFound},
	{errs.ErrAlreadyExists, codes.AlreadyExists},
	{errs.ErrNotImplemented, codes.Unimplemented},
	{errs.ErrTimeoutExceeded, codes.ResourceExhausted},
	{errs.ErrForbidden, codes.PermissionDenied},
	{errs.ErrTooManyRequests, codes.ResourceExhausted},
	{errs.ErrConflict, codes.Aborted},
	{errs.ErrInternal, codes.Internal},
}

func ToStatus(err error) error {
	if err == nil {
		return nil
	}

	for _, e := range kindCodes {
		if errors.Is(err, e.kind) {
			return buildError(e.code, err.Error())
		}
	}

	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	}

	if st, ok := status.FromError(err); ok {
		return buildError(st.Code(), st.Message())
	}

	return buildError(codes.Internal, errs.ErrInternal.Error())
}

func IsServerFault(code codes.Code) bool {
	switch code {
	case codes.Internal, codes.Unknown, codes.DataLoss:
		return true
	default:
		return false
	}
}

func buildError(code codes.Code, msg string) error {
	return status.Error(code, msg)
}
