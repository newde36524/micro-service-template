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
	for _, k := range []uint16{protocol.Register, protocol.Heartbeat} {
		packet, err := protocol.Read(s, protocol.Uplink)
		if err != nil || packet.Code != k || k == protocol.Register && string(packet.Data) != "A" {
			t.Fatalf("%d %q %v", packet.Code, packet.Data, err)
		}
		if _, err = s.Write(protocol.Encode(protocol.Packet{Header: protocol.Header{Code: k, Dst: protocol.Downlink}, Data: packet.Data})); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Write(append(protocol.Encode(protocol.Packet{Header: protocol.Header{Code: protocol.Data, Dst: protocol.Downlink}, Data: []byte("ON")}), protocol.Encode(protocol.Packet{Header: protocol.Header{Code: protocol.Heartbeat, Dst: protocol.Uplink}})...)); err != nil {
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
