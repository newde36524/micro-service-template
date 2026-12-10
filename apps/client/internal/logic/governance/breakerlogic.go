package governance

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"micro-service-template/apps/client/internal/svc"
)

type BreakerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 熔断演示
func NewBreakerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BreakerLogic {
	return &BreakerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BreakerLogic) Breaker() error {
	// todo: add your logic here and delete this line

	return nil
}
