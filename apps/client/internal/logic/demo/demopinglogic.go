package demo

import (
	"context"

	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"
	"micro-service-template/apps/sys/client/demorpc"
	"micro-service-template/common/xerr"

	"github.com/zeromicro/go-zero/core/logx"
)

type DemoPingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 调用 DemoRPC Ping
func NewDemoPingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DemoPingLogic {
	return &DemoPingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DemoPingLogic) DemoPing(req *types.DemoPingReq) (*types.DemoPingResp, error) {
	response, err := l.svcCtx.DemoRPC.Ping(l.ctx, &demorpc.Request{Ping: req.Ping})
	if err != nil {
		l.Errorf("[DemoPingLogic] error occurred while calling DemoRPC.Ping: %v", err)
		return nil, xerr.NewDBErr()
	}
	l.Infof("[DemoPingLogic] received pong: %s", response.GetPong())
	return &types.DemoPingResp{Pong: response.GetPong()}, nil
}
