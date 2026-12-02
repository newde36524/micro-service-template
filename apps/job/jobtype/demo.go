package jobtype

import "github.com/hibiken/asynq"

const (
	// DemoTaskKey 测试任务KEY
	DemoTaskKey = "demo:task:key"
)

// DemoParam 测试任务参数
type DemoParam struct {
	Payload string `json:"payload"`
}

// NewDemoTask 测试任务
func NewDemoTask(param DemoParam) (*asynq.Task, error) {
	return newAsynqTask(DemoTaskKey, param)
}
