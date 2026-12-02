// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package user

import (
	"context"
	"errors"
	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	// TODO: 模板演示账号，实际应从 DB/Redis 校验
	if req.Username != "admin" || req.Password != "123456" {
		return nil, errors.New("用户名或密码错误")
	}

	now := time.Now()
	accessExpire := l.svcCtx.Config.Auth.AccessExpire
	expireAt := now.Add(time.Duration(accessExpire) * time.Second).Unix()
	claims := jwt.MapClaims{
		"userId":   "10001",
		"username": req.Username,
		"iat":      now.Unix(),
		"exp":      expireAt,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(l.svcCtx.Config.Auth.AccessSecret))
	if err != nil {
		return nil, err
	}

	return &types.LoginResp{
		Token:    signed,
		ExpireAt: expireAt,
	}, nil
}
