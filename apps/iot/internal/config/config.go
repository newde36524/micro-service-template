// Package config 定义上行消息消费服务的配置。
package config

import (
	"errors"

	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/zrpc"
)

// Config 复用 kq 内嵌的 go-zero 服务配置。
type Config struct {
	kq.KqConf                    // Kafka 订阅及服务配置
	SysRPC    zrpc.RpcClientConf // sys 客户端，Timeout 单位毫秒
}

// Validate 拒绝可能越过未成功消息提交消费进度的配置。
func (c Config) Validate() error {
	if c.Conns != 1 || c.Consumers != 1 || c.Processors != 1 || c.ForceCommit || c.CommitInOrder {
		return errors.New("iot requires Conns=Consumers=Processors=1, ForceCommit=false and CommitInOrder=false")
	}
	return nil
}
