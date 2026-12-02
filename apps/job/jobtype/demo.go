package jobtype

import "github.com/hibiken/asynq"

const (
	// Financial 商户财务管理
	DemoTaskKey = "demo:task:key"
)

// Financial 商户财务管理
type DemoParam struct {
}

// NewFinancialTask 商户财务管理任务
func NewDemoTask() (*asynq.Task, error) {
	param := &DemoParam{}
	return newAsynqTask(DemoTaskKey, param)
}
