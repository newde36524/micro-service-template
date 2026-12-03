package demorpclogic

import (
	"context"

	"micro-service-template/apps/sys/internal/svc"
	"micro-service-template/apps/sys/pb/sys"

	"github.com/zeromicro/go-zero/core/logx"
)

type PingLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PingLogic {
	return &PingLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PingLogic) Ping(in *sys.Request) (*sys.Response, error) {
	l.Infof("[PingLogic] received ping: %s", in.GetPing())
	return &sys.Response{Pong: in.GetPing()}, nil
}
