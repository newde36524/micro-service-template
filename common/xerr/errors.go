package xerr

import "github.com/pkg/errors"

func Wrapf(err error, format string, args ...interface{}) error {
	return errors.Wrapf(err, format, args...)
}

func CodeWrapf(errCode uint32, format string, args ...interface{}) error {
	return errors.Wrapf(NewErrCode(errCode), format, args...)
}

func CodeMsgWrapf(errCode uint32, errMsg string, format string, args ...interface{}) error {
	return errors.Wrapf(NewErrCodeMsg(errCode, errMsg), format, args...)
}
