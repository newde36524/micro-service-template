{{- /* 软删除按需生成：del_state 与 delete_time 列同时存在才启用（DeleteSoft 接口声明）。 */ -}}
{{- $hasDelState := false -}}
{{- range .data.Fields }}{{- if eq .NameOriginal "del_state" }}{{- $hasDelState = true }}{{- end }}{{- end -}}
{{- $hasDeleteTime := false -}}
{{- range .data.Fields }}{{- if eq .NameOriginal "delete_time" }}{{- $hasDeleteTime = true }}{{- end }}{{- end -}}
{{- $hasSoftDel := and $hasDelState $hasDeleteTime -}}
Update(ctx context.Context,session sqlx.Session, data *{{.upperStartCamelObject}}) (sql.Result, error)
{{- range .data.Fields }}
{{- $isVersion := and (eq .NameOriginal "version") (eq .DataType "int64") }}
{{- if $isVersion }}
UpdateWithVersion(ctx context.Context,session sqlx.Session,data *{{$.upperStartCamelObject}}) error
{{- end }}
{{- end }}
Trans(ctx context.Context,fn func(context context.Context,session sqlx.Session) error) error
SelectBuilder() squirrel.SelectBuilder
{{if $hasSoftDel}}DeleteSoft(ctx context.Context,session sqlx.Session, data *{{.upperStartCamelObject}}) error{{end}}
FindSum(ctx context.Context,sumBuilder squirrel.SelectBuilder,field string) (float64,error)
FindCount(ctx context.Context,countBuilder squirrel.SelectBuilder,field string) (int64,error)
FindAll(ctx context.Context,rowBuilder squirrel.SelectBuilder,orderBy string) ([]*{{.upperStartCamelObject}},error)
FindPageListByPage(ctx context.Context,rowBuilder squirrel.SelectBuilder,page ,pageSize int64,orderBy string) ([]*{{.upperStartCamelObject}},error)
FindPageListByPageWithTotal(ctx context.Context, rowBuilder squirrel.SelectBuilder, page, pageSize int64, orderBy string) ([]*{{.upperStartCamelObject}}, int64, error)
FindPageListByIdDESC(ctx context.Context,rowBuilder squirrel.SelectBuilder ,preMinId ,pageSize int64) ([]*{{.upperStartCamelObject}},error)
FindPageListByIdASC(ctx context.Context,rowBuilder squirrel.SelectBuilder,preMaxId ,pageSize int64) ([]*{{.upperStartCamelObject}},error)
UpdateBuilderCtx(ctx context.Context, session sqlx.Session, builder squirrel.UpdateBuilder) (int64, error)
FindOneByBuilder(ctx context.Context, rowBuilder squirrel.SelectBuilder) (*{{.upperStartCamelObject}},error)