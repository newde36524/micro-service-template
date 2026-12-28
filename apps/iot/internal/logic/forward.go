// Package logic 将设备消息转发至 sys。
package logic

import (
	"context"
	"time"

	"micro-service-template/apps/iot/internal/svc"
	"micro-service-template/apps/sys/client/sys"

	"github.com/zeromicro/go-zero/core/logx"
)

// Forward 使用消费上下文和共享客户端原样转发 Kafka 键值。
// RPC 失败时阻塞当前消息并每秒重试，成功返回 nil，取消时返回上下文错误。
func Forward(ctx context.Context, svcCtx *svc.ServiceContext, key, value string) error {
	req := &sys.PrintIotMessageRequest{Key: key, Value: []byte(value)}
	for ctx.Err() == nil {
		_, err := svcCtx.Sys.PrintIotMessage(ctx, req)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		logx.WithContext(ctx).Errorf("PrintIotMessage key=%q failed, retrying in 1s: %v", key, err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return ctx.Err()
}
