// Package handler 将 Kafka 消费回调接入上行转发逻辑。
package handler

import (
	"context"

	"micro-service-template/apps/iot/internal/logic"
	"micro-service-template/apps/iot/internal/svc"
)

// UplinkHandler 负责将进程停机信号传给每次消费。
type UplinkHandler struct {
	ctx    context.Context     // 服务关闭时取消
	svcCtx *svc.ServiceContext // 共享 RPC 客户端
}

// NewUplinkHandler 绑定服务生命周期与依赖，返回 kq 消费处理器。
func NewUplinkHandler(lifetime context.Context, svcCtx *svc.ServiceContext) *UplinkHandler {
	return &UplinkHandler{ctx: lifetime, svcCtx: svcCtx}
}

// Consume 保留消息上下文并转发原始键值，停机时返回错误避免提交未处理消息。
func (h *UplinkHandler) Consume(ctx context.Context, key, value string) error {
	if err := h.ctx.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(h.ctx, cancel)
	defer stop()
	return logic.Forward(ctx, h.svcCtx, key, value)
}
