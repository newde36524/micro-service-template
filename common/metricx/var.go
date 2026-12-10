package metricx

import "github.com/zeromicro/go-zero/core/metric"

const namespace = "micro-service-template"

func NewGaugeVec(subsystem, name, help string, labels ...string) metric.GaugeVec {
	gauge := metric.NewGaugeVec(&metric.GaugeVecOpts{
		Namespace: namespace, Subsystem: subsystem, Name: name,
		Help: help, Labels: labels,
	})
	return gauge
}

func NewCounterVec(subsystem, name, help string, labels ...string) metric.CounterVec {
	counter := metric.NewCounterVec(&metric.CounterVecOpts{
		Namespace: namespace, Subsystem: subsystem, Name: name,
		Help: help, Labels: labels,
	})
	return counter
}

//todo 新增每日用户登录的指标
