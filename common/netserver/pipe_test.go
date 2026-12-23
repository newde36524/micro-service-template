package netserver

import (
	"fmt"
	"slices"
	"testing"

	"github.com/panjf2000/gnet/v2"
)

type testHandler struct {
	Temp string
}

func (h *testHandler) OnClose(ctx *ConnContext) {
	fmt.Println("OnClose befor", h.Temp)
	ctx.WithValue(h.Temp, h.Temp+"_value")
	ctx.Next()
	fmt.Println("OnClose after", ctx.Value(h.Temp))
}

func Test_Pipeline(t *testing.T) {
	/**
	output:
		OnClose befor A
		OnClose befor B
		OnClose befor C
		OnClose after C_value
		OnClose after B_value
		OnClose after A_value
	**/
	pipe := pipeLine[OnClose, ConnContext]{}
	pipe.regist(&testHandler{Temp: "A"})
	pipe.regist(&testHandler{Temp: "B"})
	pipe.regist(&testHandler{Temp: "C"})
	pipe.schedule(func(h OnClose, ctx *ConnContext, next func()) {
		ctx.next = next
		h.OnClose(ctx)
	}, new(ConnContext))
}

// TestScheduleIsolation 交错执行两次调度，验证恢复时仍沿用各自的上下文。
func TestScheduleIsolation(t *testing.T) {
	p := new(pipeLine[int, BaseContext])
	p.regist(1).regist(2).regist(3)
	a, b := new(BaseContext), new(BaseContext)
	calls := make(map[*BaseContext][]int)
	run := func(step int, ctx *BaseContext, next func()) {
		calls[ctx] = append(calls[ctx], step)
		ctx.next = next
	}
	p.schedule(run, a)
	p.schedule(run, b)
	a.Next()
	a.Next()
	b.Next()
	if !slices.Equal(calls[a], []int{1, 2, 3}) || !slices.Equal(calls[b], []int{1, 2}) {
		t.Fatalf("mixed schedules: %v", calls)
	}
}

// trafficStep 将测试函数注册为流量中间件。
type trafficStep func(*ConnContext)

// OnTraffic 将当前事件上下文交给测试函数。
func (step trafficStep) OnTraffic(ctx *ConnContext) { step(ctx) }

// TestTrafficTermination 验证终止后即使延迟调用 Next 也会跳过下游，并保留上游清理。
func TestTrafficTermination(t *testing.T) {
	var calls []string
	terminate := true
	e := &EventEngine{customerHandler: newRootCustomerHandler(
		trafficStep(func(ctx *ConnContext) {
			defer func() { calls = append(calls, "cleanup") }()
			ctx.Next()
		}),
		trafficStep(func(ctx *ConnContext) {
			defer ctx.Next()
			calls = append(calls, "handler")
			if terminate {
				ctx.Terminate()
			}
		}),
		trafficStep(func(*ConnContext) { calls = append(calls, "downstream") }),
	)}
	if action := e.OnTraffic(new(pooledConn)); action != gnet.Close || !slices.Equal(calls, []string{"handler", "cleanup"}) {
		t.Fatalf("terminated: action=%v calls=%v", action, calls)
	}
	terminate = false
	calls = nil
	if action := e.OnTraffic(new(pooledConn)); action != gnet.None || !slices.Equal(calls, []string{"handler", "downstream", "cleanup"}) {
		t.Fatalf("normal: action=%v calls=%v", action, calls)
	}
}
