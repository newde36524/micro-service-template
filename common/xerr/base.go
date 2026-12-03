package xerr

import (
	"errors"
	"fmt"
)

var ErrResourceConflict = errors.New("resource state has been modified, please refresh and try again")

type CodeError struct {
	errCode uint32
	errMsg  string
}

func (e *CodeError) GetErrCode() uint32 {
	return e.errCode
}

func (e *CodeError) GetErrMsg() string {
	return e.errMsg
}

func (e *CodeError) Error() string {
	return fmt.Sprintf("ErrCode:%d，ErrMsg:%s", e.errCode, e.errMsg)
}

//func (e *CodeError) Unwrap() error { return e }

func NewErrCodeMsg(errCode uint32, errMsg string) *CodeError {
	return &CodeError{errCode: errCode, errMsg: errMsg}
}

func NewErrCode(errCode uint32) *CodeError {
	return &CodeError{errCode: errCode, errMsg: MapErrMsg(errCode)}
}

func NewErrMsg(errMsg string) *CodeError {
	return &CodeError{errCode: SERVER_COMMON_ERROR, errMsg: errMsg}
}
func NewParamErr(errMsg string) *CodeError {
	return NewErrCodeMsg(PARAM_ERROR, errMsg)
}

func NewDBErr() *CodeError {
	return &CodeError{errCode: DB_ERROR, errMsg: MapErrMsg(DB_ERROR)}
}

func NewDataNotExistMsg(errMsg string) *CodeError {
	return &CodeError{errCode: DATA_NOT_EXIST, errMsg: errMsg}
}
