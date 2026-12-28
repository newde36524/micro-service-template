package syslogic

import (
	"bytes"
	"encoding/json"
	"testing"

	"micro-service-template/apps/sys/pb/sys"

	"github.com/zeromicro/go-zero/core/logx"
)

// TestPrintIotMessage 验证空键、控制字符与原始消息字节的单行输出。
func TestPrintIotMessage(t *testing.T) {
	var out bytes.Buffer
	previous := logx.Reset()
	defer logx.SetWriter(previous)
	logx.SetWriter(logx.NewWriter(&out))
	l := NewPrintIotMessageLogic(t.Context(), nil)
	for _, key := range []string{"", "A"} {
		out.Reset()
		resp, err := l.PrintIotMessage(&sys.PrintIotMessageRequest{Key: key, Value: []byte("a\nb")})
		var entry struct{ Content string }
		if err != nil || resp == nil || json.Unmarshal(out.Bytes(), &entry) != nil || entry.Content != `iot uplink key="`+key+`" value="a\nb"` {
			t.Fatalf("log=%q err=%v", out.String(), err)
		}
	}
}
