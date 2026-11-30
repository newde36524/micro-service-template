
{{/* 软删除按需生成：del_state 与 delete_time 列同时存在才启用（SQL 过滤 / globalkey）。 */}}{{$hasDelState := false}}{{- range .data.Fields }}{{- if eq .NameOriginal "del_state" }}{{$hasDelState = true}}{{- end }}{{- end }}{{$hasDeleteTime := false}}{{- range .data.Fields }}{{- if eq .NameOriginal "delete_time" }}{{$hasDeleteTime = true}}{{- end }}{{- end }}{{$hasSoftDel := and $hasDelState $hasDeleteTime -}}
func (m *default{{.upperStartCamelObject}}Model) FindOneBy{{.upperField}}(ctx context.Context, {{.in}}) (*{{.upperStartCamelObject}}, error) {
{{if .withCache}}{{.cacheKey}}
	var resp {{.upperStartCamelObject}}
	err := m.QueryRowIndexCtx(ctx, &resp, {{.cacheKeyVariable}}, m.formatPrimary, func(ctx context.Context, conn sqlx.SqlConn, v interface{}) (i interface{}, e error) {
	query := fmt.Sprintf("select %s from %s where {{.originalField}}{{if $hasSoftDel}} and del_state = ?{{end}} limit 1", {{.lowerStartCamelObject}}Rows, m.table)
	if err := conn.QueryRowCtx(ctx, &resp, query, {{.lowerStartCamelField}}{{if $hasSoftDel}},globalkey.DelStateNo{{end}}); err != nil {
		return nil, err
	}
	return resp.{{.upperStartCamelPrimaryKey}}, nil
	}, m.queryPrimary)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}{{else}}var resp {{.upperStartCamelObject}}
	query := fmt.Sprintf("select %s from %s where {{.originalField}}{{if $hasSoftDel}}  and del_state = ?{{end}} limit 1", {{.lowerStartCamelObject}}Rows, m.table )
	err := m.conn.QueryRowCtx(ctx, &resp, query, {{.lowerStartCamelField}}{{if $hasSoftDel}},globalkey.DelStateNo{{end}})
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}{{end}}

