package main

import (
	"context"
	"net"
	"testing"
	"time"

	"micro-service-template/apps/listener/internal/handler"
	"micro-service-template/apps/listener/internal/server/listener"
	"micro-service-template/apps/listener/internal/svc"
	"micro-service-template/apps/listener/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// TestListenerRPC 在内存连接上验证原 Ping 和新下发方法共用服务。
func TestListenerRPC(t *testing.T) {
	l := bufconn.Listen(1 << 16)
	s := grpc.NewServer()
	pb.RegisterListenerServer(s, server.NewListenerServer(&svc.ServiceContext{Packets: handler.NewPacketHandler()}))
	defer s.Stop()
	go func() { _ = s.Serve(l) }()
	conn, err := grpc.NewClient("passthrough:///listener", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return l.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	client := pb.NewListenerClient(conn)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if _, err = client.Ping(ctx, &pb.Request{}); err != nil {
		t.Fatal(err)
	}
	_, err = client.SendData(ctx, &pb.SendDataRequest{DeviceId: "A", Data: "ON"})
	if status.Code(err) != codes.NotFound {
		t.Fatal(err)
	}
}
