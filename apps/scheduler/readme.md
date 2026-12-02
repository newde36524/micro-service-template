#### 项目说明
- 当前项目主要用于提供定时任务
- 新增的定时任务必须在`LoadCronConf`中定义，例如:
```go
func (c *Config) LoadCronConf() {
	c.CronConf = []*Cronspec{
		{Spec: "* * * * *", TaskType: jobtype.DemoTaskKey}, //每分钟触发一次
	}
}
```
