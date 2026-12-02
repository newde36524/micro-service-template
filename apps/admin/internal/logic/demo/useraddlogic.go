// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package demo

import (
	"context"
	"micro-service-template/apps/admin/internal/svc"
	"micro-service-template/apps/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserAddLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增用户
func NewUserAddLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserAddLogic {
	return &UserAddLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserAddLogic) UserAdd(req *types.UserAddReq) (resp *types.UserAddResp, err error) {
	// todo: add your logic here and delete this line

	return
}
