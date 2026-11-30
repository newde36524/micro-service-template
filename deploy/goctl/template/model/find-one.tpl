{{- $hasDelState := false -}}
{{- range .data.Fields }}{{- if eq .NameOriginal "del_state" }}{{- $hasDelState = true }}{{- end }}{{- end -}}
{{- $hasDeleteTime := false -}}
{{- range .data.Fields }}{{- if eq .NameOriginal "delete_time" }}{{- $hasDeleteTime = true }}{{- end }}{{- end -}}
{{- /* 软删除按需生成：del_state 与 delete_time 列同时存在才启用（SQL 过滤 / globalkey）。 */ -}}
{{- $hasSoftDel := and $hasDelState $hasDeleteTime -}}
func (m *default{{.upperStartCamelObject}}Model) FindOne(ctx context.Context, {{.lowerStartCamelPrimaryKey}} {{.dataType}}) (*{{.upperStartCamelObject}}, error) {
	{{if .withCache}}{{.cacheKey}}
	var resp {{.upperStartCamelObject}}
	err := m.QueryRowCtx(ctx, &resp, {{.cacheKeyVariable}}, func(ctx context.Context, conn sqlx.SqlConn, v interface{}) error {
		query :=  fmt.Sprintf("select %s from %s where {{.originalPrimaryKey}} = {{if .postgreSql}}$1{{else}}?{{end}}{{if $hasSoftDel}} and del_state = ?{{end}} limit 1", {{.lowerStartCamelObject}}Rows, m.table)
		return conn.QueryRowCtx(ctx, v, query, {{.lowerStartCamelPrimaryKey}}{{if $hasSoftDel}},globalkey.DelStateNo{{end}})
	})
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}{{else}}query := fmt.Sprintf("select %s from %s where {{.originalPrimaryKey}} = {{if .postgreSql}}$1{{else}}?{{end}}{{if $hasSoftDel}}  and del_state = ?{{end}} limit 1", {{.lowerStartCamelObject}}Rows, m.table)
	var resp {{.upperStartCamelObject}}
	err := m.conn.QueryRowCtx(ctx, &resp, query, {{.lowerStartCamelPrimaryKey}}{{if $hasSoftDel}},globalkey.DelStateNo{{end}})
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}{{end}}
}
