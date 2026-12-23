package netserver

type (
	//Pipe 管道方法
	Pipe[T, C any] interface {
		regist(h T) Pipe[T, C]
		schedule(fn func(h T, ctx *C, next func()), ctx *C)
	}

	//pipeLine 装饰器模式实现链式调用
	pipeLine[T, C any] struct {
		handles []T
	}
)

// regist 注册管道方法
func (p *pipeLine[T, C]) regist(h T) Pipe[T, C] {
	p.handles = append(p.handles, h)
	return p
}

// schedule 每次调度独立持有游标和回调，避免并发连接串用上下文。
func (p *pipeLine[T, C]) schedule(fn func(h T, ctx *C, next func()), ctx *C) {
	var index int
	var next func()
	next = func() {
		if index < len(p.handles) {
			index++
			fn(p.handles[index-1], ctx, next)
		}
	}
	next()
}
