package model

import (
	"errors"
	"micro-service-template/common/wrap"
	"strings"

	"github.com/go-sql-driver/mysql"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var (
	ErrNotFound     = sqlx.ErrNotFound
	ErrNoRowsUpdate = wrap.ErrNoRowsUpdate
)

func IsErrNotFound(err error) bool {
	return errors.Is(err, sqlx.ErrNotFound)
}

func IsDuplicate(err error) bool {
	return MysqlErrCode(err) == ErrDuplicateEntryCode
}

func IsDuplicateKey(err error, uk string) bool {
	var mysqlErr *mysql.MySQLError
	ok := errors.As(err, &mysqlErr)
	if !ok {
		return false
	}
	if int(mysqlErr.Number) != ErrDuplicateEntryCode {
		return false
	}
	return strings.Contains(mysqlErr.Message, uk)
}

var (
	// ErrDuplicateEntryCode 命中唯一索引
	ErrDuplicateEntryCode = 1062
)

// MysqlErrCode 根据mysql错误信息返回错误代码
func MysqlErrCode(err error) int {
	var mysqlErr *mysql.MySQLError
	ok := errors.As(err, &mysqlErr)
	if !ok {
		return 0
	}
	return int(mysqlErr.Number)
}
