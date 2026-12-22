package protocol

import (
	"bytes"
	"strings"
	"testing"
	"testing/iotest"
)

// TestFrames 检查逐字节分片、连续帧和边界正文。
func TestFrames(t *testing.T) {
	for _, tc := range []struct {
		k     byte
		s     string
		valid bool
	}{
		{Register, "A1", true}, {Register, "", false}, {Register, "!", false}, {Register, strings.Repeat("a", 64), true}, {Register, strings.Repeat("a", 65), false}, {Heartbeat, "", true}, {Heartbeat, "0", false}, {Data, "你", true}, {Data, "", false}, {Data, "\xff", false}, {Data, strings.Repeat("a", 4096), true}, {Data, strings.Repeat("x", 4097), false}, {4, "", false},
	} {
		r := iotest.OneByteReader(bytes.NewReader(append(Encode(tc.k, tc.s), 2, 0, 0)))
		k, s, e := Read(r)
		if (e == nil) != tc.valid {
			t.Fatalf("kind %d length %d: %v", tc.k, len(tc.s), e)
		}
		if tc.valid {
			if k != tc.k || s != tc.s {
				t.Fatal("payload")
			}
			if k, _, e = Read(r); e != nil || k != Heartbeat {
				t.Fatal("second frame")
			}
		}
	}
}
