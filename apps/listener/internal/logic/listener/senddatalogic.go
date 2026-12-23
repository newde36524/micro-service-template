package listenerlogic

import (
	"context"
	"errors"

	"micro-service-template/apps/listener/internal/protocol"
	"micro-service-template/apps/listener/internal/svc"
	"micro-service-template/apps/listener/pb"
	"micro-service-template/common/device"
	"micro-service-template/common/netserver"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SendDataLogic 处理当前请求的设备下发。
type SendDataLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSendDataLogic 使用请求上下文和服务依赖构造下发逻辑。
func NewSendDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendDataLogic {
	return &SendDataLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 向指定在线设备提交文本，离线或提交失败返回错误。
func (l *SendDataLogic) SendData(in *pb.SendDataRequest) (*pb.SendDataResponse, error) {
	id, data := in.GetDeviceId(), in.GetData()
	if !device.ValidID(id) || !device.ValidData(data) {
		return nil, status.Error(codes.InvalidArgument, "设备 ID 或正文非法")
	}
	if err := l.ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}
	connID := l.svcCtx.Packets.ConnectionID(id)
	if connID == 0 {
		return nil, status.Error(codes.NotFound, "设备离线")
	}
	err := l.svcCtx.NetServer.Send(connID, protocol.Encode(protocol.Packet{
		Header: protocol.Header{
			Code: protocol.Data,
			Dst:  protocol.Downlink,
		},
		Data: []byte(data)}))
	if errors.Is(err, netserver.ErrConnNotFound) {
		return nil, status.Error(codes.NotFound, "设备离线")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "写入提交失败")
	}
	return &pb.SendDataResponse{Accepted: true}, nil
}
