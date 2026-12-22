package device

import (
	"context"

	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"
	"micro-service-template/apps/listener/client/listener"
	"micro-service-template/common/device"
	"micro-service-template/common/xerr"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SendDataLogic 处理当前请求的设备下发。
type SendDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSendDataLogic 使用请求上下文和服务依赖构造下发逻辑。
func NewSendDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendDataLogic {
	return &SendDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SendData 校验 HTTP 参数并传递请求上下文，返回受理状态或对应业务错误。
func (l *SendDataLogic) SendData(req *types.SendDataReq) (resp *types.SendDataResp, err error) {
	if !device.ValidID(req.DeviceId) || !device.ValidData(req.Data) {
		return nil, xerr.NewParamErr("设备 ID 或正文非法")
	}
	out, err := l.svcCtx.ListenerRPC.SendData(l.ctx, &listener.SendDataRequest{DeviceId: req.DeviceId, Data: req.Data})
	if err != nil {
		switch status.Code(err) {
		case codes.InvalidArgument:
			return nil, xerr.NewParamErr("设备 ID 或正文非法")
		case codes.NotFound:
			return nil, xerr.NewErrCodeMsg(xerr.DATA_NOT_EXIST, "设备离线")
		case codes.Internal:
			return nil, xerr.NewErrMsg("写入提交失败")
		default:
			return nil, xerr.NewErrMsg("设备服务不可用")
		}
	}
	return &types.SendDataResp{Accepted: out.GetAccepted()}, nil
}
