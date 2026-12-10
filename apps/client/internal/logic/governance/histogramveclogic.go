package governance

import (
	"context"
	"maps"

	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/metric"
)

type HistogramVecLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注册 Histogram Vec
func NewHistogramVecLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HistogramVecLogic {
	return &HistogramVecLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HistogramVecLogic) HistogramVec(req *types.HistogramVecReq) error {
	opts := vectorOptions(&req.MetricVectorReq)
	if err := validateMetric(opts, req.ConstLabels, "le"); err != nil {
		return err
	}
	for index, boundary := range req.Buckets {
		if !finite(boundary) || (index > 0 && boundary <= req.Buckets[index-1]) {
			return invalidMetric("直方图桶边界必须为有限且严格递增的数字")
		}
	}
	config := metric.HistogramVecOpts{
		Namespace: opts.Namespace, Subsystem: opts.Subsystem, Name: opts.Name,
		Help: opts.Help, Labels: opts.Labels,
		Buckets: append([]float64(nil), req.Buckets...), ConstLabels: maps.Clone(req.ConstLabels),
	}
	if len(config.ConstLabels) == 0 {
		config.ConstLabels = nil
	}
	return recordMetric(&req.MetricVectorReq, opts, config, func() func(float64, ...string) { return metric.NewHistogramVec(&config).ObserveFloat })
}
