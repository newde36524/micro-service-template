
{{/* 软删除按需生成：del_state 与 delete_time 列同时存在才启用（Insert 初始化 / globalkey）。 */}}{{$hasDelState := false}}{{- range .data.Fields }}{{- if eq .NameOriginal "del_state" }}{{$hasDelState = true}}{{- end }}{{- end }}{{$hasDeleteTime := false}}{{- range .data.Fields }}{{- if eq .NameOriginal "delete_time" }}{{$hasDeleteTime = true}}{{- end }}{{- end }}{{$hasSoftDel := and $hasDelState $hasDeleteTime -}}
func (m *default{{.upperStartCamelObject}}Model) Insert(ctx context.Context,session sqlx.Session, data *{{.upperStartCamelObject}}) (sql.Result,error) {
{{if $hasSoftDel}}	data.DeleteTime = time.Unix(0,0)
	data.DelState = globalkey.DelStateNo
{{end}}	{{if .withCache}}{{.keys}}
	sqlResult, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
	query := fmt.Sprintf("insert into %s (%s) values ({{.expression}})", m.table, {{.lowerStartCamelObject}}RowsExpectAutoSet)
	if session != nil{
		return session.ExecCtx(ctx,query,{{.expressionValues}})
	}
	return conn.ExecCtx(ctx, query, {{.expressionValues}})
	}, {{.keyValues}})
	if err != nil {
	    return nil, err
	}
	data.Id, err = sqlResult.LastInsertId()
	if err != nil {
        return nil, err
	}
	return sqlResult, nil
	{{else}}
	query := fmt.Sprintf("insert into %s (%s) values ({{.expression}})", m.table, {{.lowerStartCamelObject}}RowsExpectAutoSet)
	if session == nil{
		session = m.conn
	}
	sqlResult, err := session.ExecCtx(ctx, query, {{.expressionValues}})
	if err != nil {
	    return nil, err
	}
	data.Id, err = sqlResult.LastInsertId()
	if err != nil {
        return nil, err
	}
	return sqlResult, nil{{end}}
}

