// Package svc 管理 IoT 消费端依赖。
package svc

import (
	"micro-service-template/apps/iot/internal/config"
	"micro-service-template/apps/sys/client/sys"

	"github.com/zeromicro/go-zero/zrpc"
)

// ServiceContext 在消费回调间复用生成的客户端。
type ServiceContext struct {
	Sys sys.Sys // 打印设备上行消息的 RPC 客户端
}

// NewServiceContext 使用已加载的服务配置创建客户端，配置无效时终止启动。
func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{Sys: sys.NewSys(zrpc.MustNewClient(c.SysRPC))}
}
