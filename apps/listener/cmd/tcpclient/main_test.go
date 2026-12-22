package main

import (
	"net"
	"testing"
	"time"

	"micro-service-template/apps/listener/internal/protocol"
)

// TestServe 验证注册、心跳、接收文本及错误断开。
func TestServe(t *testing.T) {
	c, s := net.Pipe()
	defer func() { _ = c.Close() }()
	defer func() { _ = s.Close() }()
	_ = s.SetDeadline(time.Now().Add(2 * time.Second))
	result := make(chan error, 1)
	go func() { result <- serve(c, "A", 10*time.Millisecond) }()
	for _, k := range []byte{protocol.Register, protocol.Heartbeat} {
		kind, body, err := protocol.Read(s)
		if err != nil || kind != k || k == protocol.Register && body != "A" {
			t.Fatalf("%d %q %v", kind, body, err)
		}
		if _, err = s.Write(protocol.Encode(k, body)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Write(append(protocol.Encode(protocol.Data, "ON"), 4, 0, 0)); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err != protocol.ErrFrame {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("client stuck")
	}
}
