#!/bin/bash

table=""
dir="./internal/model"
url="root:abc123456@tcp(127.0.0.1:13306)/dev"
template_home="./deploy/goctl/template"

usage() {
    echo "用法: $0 <表名> [-dir <输出目录>] [-url <MySQL DSN>] [--home <模板目录>]" >&2
    exit 2
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        -dir|-url|--home)
            [[ $# -ge 2 && -n "$2" && "$2" != -* ]] || usage
            case "$1" in
                -dir) dir="$2" ;;
                -url) url="$2" ;;
                --home) template_home="$2" ;;
            esac
            shift 2
            ;;
        -*)
            usage
            ;;
        *)
            [[ -z "$table" && -n "$1" ]] || usage
            table="$1"
            shift
            ;;
    esac
done

[[ -n "$table" ]] || usage
goctl model mysql datasource -url "$url" -table "$table" -dir "$dir" --home "$template_home"
