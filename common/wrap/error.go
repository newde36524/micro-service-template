package wrap

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// ErrNoRowsUpdate 表示更新未改变任何行，各 model 包共用此哨兵以支持 errors.Is。
var ErrNoRowsUpdate = errors.New("update db no rows change")

const duplicateEntryCode uint16 = 1062

func MysqlErr[T any](item *T, err error) (*T, error) {
	if err == nil {
		return item, nil
	}
	if errors.Is(err, sqlx.ErrNotFound) {
		return new(T), nil
	}
	return item, err
}

func IsMysqlDuplicateErr(err error) bool {
	var myerr *mysql.MySQLError
	ok := errors.As(err, &myerr)
	if !ok {
		return false
	}
	switch myerr.Number {
	case duplicateEntryCode:
		return true
	default:
		return false
	}
}

type jsonWrapper struct {
	V any
}

func (w jsonWrapper) String() string {
	b, err := json.Marshal(w.V)
	if err != nil {
		return ""
	}
	return string(b)
}

func Json(v any) fmt.Stringer {
	return jsonWrapper{V: v}
}
