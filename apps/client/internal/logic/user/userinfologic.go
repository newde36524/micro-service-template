// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package user

import (
	"context"
	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserInfoLogic) UserInfo() (resp *types.UserInfoResp, err error) {
	// JWT 中间件（rest.WithJwt）校验通过后，会把自定义 claims 以 claim 名为 key 存入 context
	userId, _ := l.ctx.Value("userId").(string)
	username, _ := l.ctx.Value("username").(string)
	return &types.UserInfoResp{
		UserId:   userId,
		Username: username,
	}, nil
}
