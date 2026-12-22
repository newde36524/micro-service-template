// Package device 定义 HTTP 和 TCP 共用的设备参数约束。
package device

import (
	"regexp"
	"unicode/utf8"
)

const (
	MaxID   = 64   // 设备 ID 的字节上限
	MaxData = 4096 // 下发文本的字节上限
)

// idPattern 区分大小写，仅允许 ASCII 标识符。
var idPattern = regexp.MustCompile("^[a-zA-Z0-9_-]+$")

// ValidID 判断客户端自定义 ID 是否满足协议。
func ValidID(id string) bool { return len(id) <= MaxID && idPattern.MatchString(id) }

// ValidData 判断文本是否非空、长度合规且编码有效。
func ValidData(data string) bool {
	return len(data) > 0 && len(data) <= MaxData && utf8.ValidString(data)
}
