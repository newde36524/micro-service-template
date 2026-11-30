func (data *{{.upperStartCamelObject}}) toSetMap() map[string]any {
    return map[string]any{ {{- range .fields }}
    "{{.NameOriginal}}": data.{{.UpperName}},{{- end }}
    }
}
