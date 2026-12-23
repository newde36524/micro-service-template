package listenerlogic

import (
	"io"
	"net"
	"testing"

	"micro-service-template/apps/listener/internal/handler"
	"micro-service-template/apps/listener/internal/svc"
	"micro-service-template/apps/listener/pb"
	"micro-service-template/common/netserver"

	"github.com/panjf2000/gnet/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fakeConn 提供注册帧和设备上下文，不实现异步发送。
type fakeConn struct {
	gnet.Conn
	state any
	input []byte
}

func (*fakeConn) RemoteAddr() net.Addr         { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1234} }
func (c *fakeConn) Context() any               { return c.state }
func (c *fakeConn) SetContext(v any)           { c.state = v }
func (c *fakeConn) InboundBuffered() int       { return len(c.input) }
func (c *fakeConn) Peek(n int) ([]byte, error) { return c.input[:n], nil }
func (c *fakeConn) Discard(n int) (int, error) {
	c.input = c.input[n:]
	return n, nil
}
func (*fakeConn) Write(b []byte) (int, error) { return len(b), nil }

// fakeServer 记录 RPC 向连接池提交的编号和完整帧。
type fakeServer struct {
	netserver.NetServer
	id    uint64
	frame string
	err   error
	calls int
}

func (s *fakeServer) Send(id uint64, b []byte) error {
	s.id, s.frame = id, string(b)
	s.calls++
	return s.err
}

// TestDelivery 检查下发地址、帧、提交错误与地址复用后的设备隔离。
func TestDelivery(t *testing.T) {
	h := handler.NewPacketHandler()
	srv := new(fakeServer)
	e := netserver.NewEventEngine()
	e.Regist(h)
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	l := NewSendDataLogic(t.Context(), &svc.ServiceContext{Packets: h, NetServer: srv})
	req := &pb.SendDataRequest{DeviceId: "A", Data: "ON"}
	check := func(in *pb.SendDataRequest, want codes.Code) {
		t.Helper()
		out, e := l.SendData(in)
		if status.Code(e) != want || out.GetAccepted() != (want == codes.OK) {
			t.Fatalf("%v %v", out, e)
		}
	}
	check(nil, codes.InvalidArgument)
	check(req, codes.NotFound)
	if srv.calls != 0 {
		t.Fatal("unexpected send")
	}
	a := &fakeConn{input: []byte("\x00\x01\x00\x01\x00\x00A")}
	e.OnOpen(a)
	e.OnTraffic(a)
	check(req, codes.OK)
	if srv.id == 0 || srv.id != h.ConnectionID("A") || srv.frame != "\x00\x02\x00\x03\x00\x01ON" || srv.calls != 1 {
		t.Fatal("routing")
	}
	srv.err = io.ErrClosedPipe
	check(req, codes.Internal)
	srv.err = netserver.ErrConnNotFound
	check(req, codes.NotFound)
	srv.err = nil
	old := srv.id
	e.OnClose(a, nil)
	b := &fakeConn{input: []byte("\x00\x01\x00\x01\x00\x00B")}
	e.OnOpen(b)
	e.OnTraffic(b)
	e.OnClose(a, nil)
	check(req, codes.NotFound)
	if srv.calls != 3 {
		t.Fatal("sent A command to B")
	}
	check(&pb.SendDataRequest{DeviceId: "B", Data: "ON"}, codes.OK)
	if srv.id == old || srv.id != h.ConnectionID("B") {
		t.Fatal("reused ID")
	}
	e.OnClose(b, nil)
}
