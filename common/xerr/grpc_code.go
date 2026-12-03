package xerr

import (
	"github.com/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Wrap(err error, msg string) error {
	return errors.Wrap(err, msg)
}

func GetErrMsgFromGrpcError(err error) string {
	if err == nil {
		return ""
	}
	e, ok := status.FromError(err)
	if ok {
		return e.Message()
	}
	return err.Error()
}

func GetGrpcErr(err error) *status.Status {
	if err == nil {
		return status.New(codes.Unknown, "Unknown")
	}
	e, _ := status.FromError(err)
	return e
}
