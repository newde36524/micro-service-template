package governance

import (
	"math"
	"reflect"
	"sync"
	"testing"

	"micro-service-template/apps/client/internal/types"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/zeromicro/go-zero/core/metric"
	promagent "github.com/zeromicro/go-zero/core/prometheus"
)

func TestMetricVectors(t *testing.T) {
	promagent.Enable()
	common := types.MetricVectorReq{Namespace: "governance_test", Subsystem: "vec", Help: "Help text", Labels: []string{"route"}, LabelValues: []string{"/test"}, Value: 1.5}
	opts := metric.VectorOpts{Namespace: common.Namespace, Subsystem: common.Subsystem, Help: common.Help, Labels: common.Labels}
	for _, tc := range []struct {
		name     string
		register func(types.MetricVectorReq) error
		want     func(metric.VectorOpts) any
	}{
		{"gauge", func(req types.MetricVectorReq) error { return (&GaugeVecLogic{}).GaugeVec(&req) }, func(v metric.VectorOpts) any { return metric.GaugeVecOpts(v) }},
		{"counter", func(req types.MetricVectorReq) error { return (&CounterVecLogic{}).CounterVec(&req) }, func(v metric.VectorOpts) any { return metric.CounterVecOpts(v) }},
		{"histogram", func(req types.MetricVectorReq) error {
			return (&HistogramVecLogic{}).HistogramVec(&types.HistogramVecReq{MetricVectorReq: req, Buckets: []float64{1, 2}, ConstLabels: map[string]string{"region": "test"}})
		}, func(v metric.VectorOpts) any {
			return metric.HistogramVecOpts{Namespace: v.Namespace, Subsystem: v.Subsystem, Name: v.Name, Help: v.Help, Labels: v.Labels, Buckets: []float64{1, 2}, ConstLabels: map[string]string{"region": "test"}}
		}},
		{"summary", func(req types.MetricVectorReq) error {
			return (&SummaryVecLogic{}).SummaryVec(&types.SummaryVecReq{MetricVectorReq: req, Objectives: map[string]float64{"0.95": 0.01}})
		}, func(v metric.VectorOpts) any {
			return metric.SummaryVecOpts{VecOpt: v, Objectives: map[float64]float64{0.95: 0.01}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := common
			req.Name = tc.name
			var wg sync.WaitGroup
			for range 8 {
				wg.Go(func() {
					if err := tc.register(req); err != nil {
						t.Errorf("concurrent registration: %v", err)
					}
				})
			}
			wg.Wait()
			want := opts
			want.Name = tc.name
			if got := metricRegistration.vectors["governance_test_vec_"+tc.name].config; !reflect.DeepEqual(got, tc.want(want)) {
				t.Errorf("registered config = %#v, want %#v", got, tc.want(want))
			}
			families, err := prometheus.DefaultGatherer.Gather()
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, family := range families {
				if family.GetName() != "governance_test_vec_"+tc.name {
					continue
				}
				found = true
				sample := family.GetMetric()[0]
				switch tc.name {
				case "gauge":
					if sample.GetGauge().GetValue() != 1.5 {
						t.Error("gauge value must be set to 1.5")
					}
				case "counter":
					if sample.GetCounter().GetValue() != 12 {
						t.Error("counter must accumulate eight increments")
					}
				case "histogram":
					if sample.GetHistogram().GetSampleCount() != 8 || sample.GetHistogram().GetSampleSum() != 12 {
						t.Error("histogram must record all eight samples")
					}
				case "summary":
					if sample.GetSummary().GetSampleCount() != 8 || sample.GetSummary().GetSampleSum() != 12 {
						t.Error("summary must record all eight samples")
					}
				}
			}
			if !found {
				t.Fatal("metric missing from Prometheus registry")
			}
			req.Help = "Conflicting help"
			if err := tc.register(req); err == nil {
				t.Error("expected same-name conflict")
			}
		})
	}
}

func TestMetricValidation(t *testing.T) {
	valid := types.MetricVectorReq{Name: "metric_validation", Help: "help"}
	for _, req := range []types.MetricVectorReq{
		{Help: "help"}, {Name: "bad-name", Help: "help"}, {Name: "valid", Help: " "},
		{Name: "valid", Help: "help", Labels: []string{"a", "a"}},
		{Name: "valid", Help: "help", Labels: []string{"__internal"}},
	} {
		if err := (&GaugeVecLogic{}).GaugeVec(&req); err == nil {
			t.Errorf("accepted %#v", req)
		}
	}
	for _, buckets := range [][]float64{{2, 1}, {1, 1}, {math.Inf(1)}, {math.NaN()}} {
		if err := (&HistogramVecLogic{}).HistogramVec(&types.HistogramVecReq{MetricVectorReq: valid, Buckets: buckets}); err == nil {
			t.Errorf("accepted buckets %v", buckets)
		}
	}
	for _, objectives := range []map[string]float64{
		{"x": 0.01}, {"NaN": 0.01}, {"1.1": 0.01}, {"0.9": 0},
		{"0.9": 1}, {"0.9": 0.01, "0.90": 0.02},
	} {
		if err := (&SummaryVecLogic{}).SummaryVec(&types.SummaryVecReq{MetricVectorReq: valid, Objectives: objectives}); err == nil {
			t.Errorf("accepted objectives %v", objectives)
		}
	}
}

func TestMetricSampleValidation(t *testing.T) {
	promagent.Enable()
	valid := types.MetricVectorReq{Name: "sample_validation", Help: "help", Labels: []string{"route"}}
	if err := (&GaugeVecLogic{}).GaugeVec(&valid); err == nil {
		t.Error("expected missing label values to be rejected")
	}
	valid.LabelValues = []string{"/test"}
	valid.Value = math.Inf(1)
	if err := (&GaugeVecLogic{}).GaugeVec(&valid); err == nil {
		t.Error("expected non-finite samples to be rejected")
	}
	valid.Value = -1
	if err := (&CounterVecLogic{}).CounterVec(&valid); err == nil {
		t.Error("expected a negative counter increment to be rejected")
	}
	if err := (&GaugeVecLogic{}).GaugeVec(&valid); err != nil {
		t.Errorf("gauge should accept finite negative values: %v", err)
	}
}
