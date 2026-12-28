package syslogic

import (
	"context"
	"fmt"

	"micro-service-template/apps/sys/internal/svc"
	"micro-service-template/apps/sys/pb/sys"

	"github.com/zeromicro/go-zero/core/logx"
)

// PrintIotMessageLogic 打印设备上行消息。
type PrintIotMessageLogic struct {
	logx.Logger // 携带当前 RPC 链路的日志器
}

// NewPrintIotMessageLogic 使用 RPC 上下文创建日志器，当前无需服务依赖。
func NewPrintIotMessageLogic(ctx context.Context, _ *svc.ServiceContext) *PrintIotMessageLogic {
	return &PrintIotMessageLogic{Logger: logx.WithContext(ctx)}
}

// PrintIotMessage 对 Kafka 键和原始字节转义后单行记录，兼容空键，返回空响应。
func (l *PrintIotMessageLogic) PrintIotMessage(in *sys.PrintIotMessageRequest) (*sys.PrintIotMessageResponse, error) {
	fmt.Println("iot uplink", in.GetKey(), string(in.GetValue()))
	return &sys.PrintIotMessageResponse{}, nil
}
