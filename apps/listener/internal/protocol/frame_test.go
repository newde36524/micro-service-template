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
		k     uint16
		s     string
		valid bool
	}{
		{Register, "A1", true}, {Register, "", false}, {Register, "!", false}, {Register, strings.Repeat("a", 64), true}, {Register, strings.Repeat("a", 65), false}, {Heartbeat, "", true}, {Heartbeat, "0", false}, {Data, "你", true}, {Data, "", false}, {Data, "\xff", false}, {Data, strings.Repeat("a", 4096), true}, {Data, strings.Repeat("x", 4097), false}, {4, "", false},
	} {
		r := iotest.OneByteReader(bytes.NewReader(append(Encode(Packet{Header: Header{Code: tc.k, Dst: Downlink}, Data: []byte(tc.s)}), Encode(Packet{Header: Header{Code: Heartbeat, Dst: Downlink}})...)))
		packet, e := Read(r, Downlink)
		if (e == nil) != tc.valid {
			t.Fatalf("kind %d length %d: %v", tc.k, len(tc.s), e)
		}
		if tc.valid {
			if packet.Code != tc.k || string(packet.Data) != tc.s {
				t.Fatal("payload")
			}
			if packet, e = Read(r, Downlink); e != nil || packet.Code != Heartbeat {
				t.Fatal("second frame")
			}
		}
	}
}

// TestWireFormat 用独立的字节样例验证方向、字段偏移和大端序。
func TestWireFormat(t *testing.T) {
	for _, tc := range []struct {
		code       uint16
		dst        byte
		body, wire string
	}{
		{Register, Uplink, "A1", "\x00\x02\x00\x01\x00\x00A1"},
		{Register, Downlink, "A1", "\x00\x02\x00\x01\x00\x01A1"},
		{Heartbeat, Uplink, "", "\x00\x00\x00\x02\x00\x00"},
		{Heartbeat, Downlink, "", "\x00\x00\x00\x02\x00\x01"},
		{Data, Downlink, "ON", "\x00\x02\x00\x03\x00\x01ON"},
		{Data, Downlink, strings.Repeat("a", 256), "\x01\x00\x00\x03\x00\x01" + strings.Repeat("a", 256)},
	} {
		if got := Encode(Packet{Header: Header{Code: tc.code, Dst: tc.dst}, Data: []byte(tc.body)}); string(got) != tc.wire {
			t.Fatalf("got %x, want %x", got, tc.wire)
		}
		p, err := Read(strings.NewReader(tc.wire), tc.dst)
		if err != nil || p.Size() != len(tc.wire) || p.Code != tc.code || p.Flag != 0 || p.Dst != tc.dst || string(p.Data) != tc.body {
			t.Fatalf("packet %+v, err %v", p, err)
		}
		if _, err := Read(strings.NewReader(tc.wire), tc.dst^1); err != ErrFrame {
			t.Fatalf("wrong direction: %v", err)
		}
	}
}

// TestInvalidHeader 验证帧头错误无需等待正文，截断帧不能交付业务。
func TestInvalidHeader(t *testing.T) {
	for _, h := range [][]byte{
		{0, 1, 0, 1, 1, 0}, {0, 1, 0, 1, 0, 2}, {0, 1, 1, 1, 0, 0}, {0, 1, 0, 3, 0, 0},
	} {
		if _, err := Read(bytes.NewReader(h), Uplink); err != ErrFrame {
			t.Fatalf("header %x: %v", h, err)
		}
	}
	wire := Encode(Packet{Header: Header{Code: Register, Dst: Uplink}, Data: []byte("A1")})
	for n := range len(wire) {
		if _, err := Read(bytes.NewReader(wire[:n]), Uplink); err == nil {
			t.Fatalf("accepted %d bytes", n)
		}
	}
}

// TestParseFrame 验证完整帧解析会填充正文，拒绝缺失或多余字节。
func TestParseFrame(t *testing.T) {
	frame := []byte("\x00\x02\x00\x01\x00\x00A1")
	p, err := Parse(frame, Uplink)
	if err != nil || p.Code != Register || p.BodyLen != 2 || string(p.Data) != "A1" {
		t.Fatalf("register %+v, err %v", p, err)
	}
	for _, bad := range [][]byte{frame[:HeadLen], frame[:len(frame)-1], append(frame, 0)} {
		if _, err := Parse(bad, Uplink); err != ErrFrame {
			t.Fatalf("accepted %x: %v", bad, err)
		}
	}
}
