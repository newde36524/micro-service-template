package governance

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"micro-service-template/apps/client/internal/svc"
)

type LimitLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 限流演示
func NewLimitLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LimitLogic {
	return &LimitLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LimitLogic) Limit() error {
	// todo: add your logic here and delete this line

	return nil
}
