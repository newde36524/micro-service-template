package conf

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type DBConf struct {
	DataSource     string
	DisableStmtLog bool `json:",optional"` // nolint:staticcheck
}

func (db DBConf) NewMysql(opts ...sqlx.SqlOption) sqlx.SqlConn {
	if db.DisableStmtLog {
		sqlx.DisableStmtLog()
	}
	return sqlx.NewMysql(db.DataSource, opts...)
}
