package {{.pkg}}

import (
    "micro-service-template/common/wrap"
    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

var ErrNotFound = sqlx.ErrNotFound
var ErrNoRowsUpdate = wrap.ErrNoRowsUpdate
