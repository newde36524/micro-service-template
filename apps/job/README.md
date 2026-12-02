#### 项目说明
- 当前项目用于注册异步任务和定时任务
- 对于新增的每个任务都应在`jobtype`中设置任务唯一的Key、对应的任务参数、任务创建方法，例如:
```go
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
```