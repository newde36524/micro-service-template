{{- /* 软删除按需生成：del_state 与 delete_time 列同时存在才启用（SQL 过滤 / globalkey）。 */ -}}
{{- $hasDelState := false -}}
{{- range .data.Fields }}{{- if eq .NameOriginal "del_state" }}{{- $hasDelState = true }}{{- end }}{{- end -}}
{{- $hasDeleteTime := false -}}
{{- range .data.Fields }}{{- if eq .NameOriginal "delete_time" }}{{- $hasDeleteTime = true }}{{- end }}{{- end -}}
{{- $hasSoftDel := and $hasDelState $hasDeleteTime -}}
func (m *default{{.upperStartCamelObject}}Model) formatPrimary(primary interface{}) string {
	return fmt.Sprintf("%s%v", {{.primaryKeyLeft}}, primary)
}
func (m *default{{.upperStartCamelObject}}Model) queryPrimary(ctx context.Context, conn sqlx.SqlConn, v, primary interface{}) error {
	query := fmt.Sprintf("select %s from %s where {{.originalPrimaryField}} = {{if .postgreSql}}$1{{else}}?{{end}}{{if $hasSoftDel}} and del_state = ?{{end}} limit 1", {{.lowerStartCamelObject}}Rows, m.table )
	return conn.QueryRowCtx(ctx, v, query, primary{{if $hasSoftDel}},globalkey.DelStateNo{{end}})
}
