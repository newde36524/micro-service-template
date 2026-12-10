package governance

import (
	"math"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"micro-service-template/apps/client/internal/types"
	"micro-service-template/common/xerr"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/zeromicro/go-zero/core/metric"
	promagent "github.com/zeromicro/go-zero/core/prometheus"
)

var (
	metricNamePattern  = regexp.MustCompile(`^[a-zA-Z_:][a-zA-Z0-9_:]*$`)
	labelNamePattern   = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	metricRegistration = struct {
		sync.Mutex
		vectors map[string]registeredMetric
	}{vectors: make(map[string]registeredMetric)}
)

func invalidMetric(message string) error {
	return xerr.NewErrCodeMsg(xerr.PARAM_ERROR, message)
}

func validateMetric(opts metric.VectorOpts, constants map[string]string, reservedLabel string) error {
	for _, part := range []string{opts.Namespace, opts.Subsystem, opts.Name} {
		if part != "" && !metricNamePattern.MatchString(part) {
			return invalidMetric("指标名称包含非法字符")
		}
	}
	if opts.Name == "" || strings.TrimSpace(opts.Help) == "" {
		return invalidMetric("指标名称及说明不能为空")
	}
	seen := make(map[string]struct{}, len(opts.Labels)+len(constants))
	addLabel := func(label string) bool {
		if !labelNamePattern.MatchString(label) || strings.HasPrefix(label, "__") || label == reservedLabel {
			return false
		}
		if _, exists := seen[label]; exists {
			return false
		}
		seen[label] = struct{}{}
		return true
	}
	for _, label := range opts.Labels {
		if !addLabel(label) {
			return invalidMetric("指标标签非法或重复")
		}
	}
	for label := range constants {
		if !addLabel(label) {
			return invalidMetric("指标标签非法或重复")
		}
	}
	return nil
}

type registeredMetric struct {
	config any
	write  func(float64, ...string)
}

func recordMetric(req *types.MetricVectorReq, opts metric.VectorOpts, config any, construct func() func(float64, ...string)) error {
	if !finite(req.Value) {
		return invalidMetric("指标数值必须为有限数字")
	}
	if len(req.LabelValues) != len(opts.Labels) {
		return invalidMetric("标签值数量必须与标签名一致")
	}
	if !promagent.Enabled() {
		return xerr.NewErrCodeMsg(xerr.SERVER_COMMON_ERROR, "Prometheus 指标采集尚未启用")
	}
	write, err := getMetricWriter(opts, config, construct)
	if err != nil {
		return err
	}
	write(req.Value, req.LabelValues...)
	return nil
}

func getMetricWriter(opts metric.VectorOpts, config any, construct func() func(float64, ...string)) (write func(float64, ...string), err error) {
	name := prometheus.BuildFQName(opts.Namespace, opts.Subsystem, opts.Name)
	metricRegistration.Lock()
	defer metricRegistration.Unlock()
	if registered, exists := metricRegistration.vectors[name]; exists {
		if reflect.DeepEqual(registered.config, config) {
			return registered.write, nil
		}
		return nil, invalidMetric("同名指标已使用不同配置注册")
	}
	// go-zero uses prometheus.MustRegister, which panics on registry conflicts.
	defer func() {
		if recover() != nil {
			err = invalidMetric("指标注册失败，指标名称或配置存在冲突")
		}
	}()
	write = construct()
	metricRegistration.vectors[name] = registeredMetric{config: config, write: write}
	return write, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func vectorOptions(req *types.MetricVectorReq) metric.VectorOpts {
	return metric.VectorOpts{
		Namespace: req.Namespace, Subsystem: req.Subsystem, Name: req.Name,
		Help: req.Help, Labels: req.Labels,
	}
}
