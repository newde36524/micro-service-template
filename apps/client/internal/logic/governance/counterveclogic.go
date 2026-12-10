package governance

import (
	"context"

	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/metric"
)

type CounterVecLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注册 Counter Vec
func NewCounterVecLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CounterVecLogic {
	return &CounterVecLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CounterVecLogic) CounterVec(req *types.MetricVectorReq) error {
	if req.Value < 0 {
		return invalidMetric("Counter 增量不能为负数")
	}
	opts := vectorOptions(req)
	if err := validateMetric(opts, nil, ""); err != nil {
		return err
	}
	config := metric.CounterVecOpts(opts)
	return recordMetric(req, opts, config, func() func(float64, ...string) { return metric.NewCounterVec(&config).Add })
}
