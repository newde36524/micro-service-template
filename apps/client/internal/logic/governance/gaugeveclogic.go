package governance

import (
	"context"

	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/metric"
)

type GaugeVecLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注册 Gauge Vec
func NewGaugeVecLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GaugeVecLogic {
	return &GaugeVecLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GaugeVecLogic) GaugeVec(req *types.MetricVectorReq) error {
	opts := vectorOptions(req)
	if err := validateMetric(opts, nil, ""); err != nil {
		return err
	}
	config := metric.GaugeVecOpts(opts)
	return recordMetric(req, opts, config, func() func(float64, ...string) { return metric.NewGaugeVec(&config).Set })
}
