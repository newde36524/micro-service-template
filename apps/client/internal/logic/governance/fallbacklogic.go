package governance

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"micro-service-template/apps/client/internal/svc"
)

type FallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 降级演示
func NewFallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FallbackLogic {
	return &FallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FallbackLogic) Fallback() error {
	// todo: add your logic here and delete this line

	return nil
}
