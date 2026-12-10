package governance

import (
	"context"
	"strconv"

	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/metric"
)

type SummaryVecLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注册 Summary Vec
func NewSummaryVecLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SummaryVecLogic {
	return &SummaryVecLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SummaryVecLogic) SummaryVec(req *types.SummaryVecReq) error {
	opts := vectorOptions(&req.MetricVectorReq)
	if err := validateMetric(opts, nil, "quantile"); err != nil {
		return err
	}
	var objectives map[float64]float64
	if len(req.Objectives) > 0 {
		objectives = make(map[float64]float64, len(req.Objectives))
	}
	for key, tolerance := range req.Objectives {
		quantile, err := strconv.ParseFloat(key, 64)
		if err != nil || !finite(quantile) || quantile < 0 || quantile > 1 ||
			!finite(tolerance) || tolerance <= 0 || tolerance >= 1 {
			return invalidMetric("分位数必须在 [0,1] 内，允许误差必须在 (0,1) 内")
		}
		if _, exists := objectives[quantile]; exists {
			return invalidMetric("分位数重复")
		}
		objectives[quantile] = tolerance
	}
	config := metric.SummaryVecOpts{VecOpt: opts, Objectives: objectives}
	return recordMetric(&req.MetricVectorReq, opts, config, func() func(float64, ...string) { return metric.NewSummaryVec(&config).Observe })
}
