{{- /* 软删除按需生成：del_state 与 delete_time 列同时存在才 import globalkey。 */ -}}
{{- $hasDelState := false -}}
{{- range .data.Fields }}{{- if eq .NameOriginal "del_state" }}{{- $hasDelState = true }}{{- end }}{{- end -}}
{{- $hasDeleteTime := false -}}
{{- range .data.Fields }}{{- if eq .NameOriginal "delete_time" }}{{- $hasDeleteTime = true }}{{- end }}{{- end -}}
{{- $hasSoftDel := and $hasDelState $hasDeleteTime -}}
import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	{{if .time}}"time"{{end}}
{{if $hasSoftDel}}
	"micro-service-template/common/globalkey"

{{end}}	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/stores/builder"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/core/stringx"

	{{.third}}
)
