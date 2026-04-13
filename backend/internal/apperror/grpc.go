package apperror

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ToGRPC(err error) error {
	if err == nil {
		return nil
	}

	appErr, ok := As(err)
	if !ok {
		return status.Error(codes.Internal, err.Error())
	}

	switch appErr.Kind {
	case KindInvalidArgument:
		return status.Error(codes.InvalidArgument, appErr.Message)
	case KindNotFound:
		return status.Error(codes.NotFound, appErr.Message)
	case KindPermissionDenied:
		return status.Error(codes.PermissionDenied, appErr.Message)
	case KindUnauthenticated:
		return status.Error(codes.Unauthenticated, appErr.Message)
	case KindConflict:
		return status.Error(codes.AlreadyExists, appErr.Message)
	default:
		return status.Error(codes.Internal, appErr.Error())
	}
}
