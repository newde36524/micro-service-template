package netserver

type (
	//Pipe 管道方法
	Pipe[T any] interface {
		regist(h T) Pipe[T]
		schedule(fn func(h T, ctx *ConnContext), ctx *ConnContext)
	}

	//pipeLine 装饰器模式实现链式调用
	pipeLine[T any] struct {
		handles []T
	}
)

// regist 注册管道方法
func (p *pipeLine[T]) regist(h T) Pipe[T] {
	p.handles = append(p.handles, h)
	return p
}

// schedule pipeline provider
func (p *pipeLine[T]) schedule(fn func(h T, ctx *ConnContext), ctx *ConnContext) {
	var index int
	ctx.next = func() {
		if index < len(p.handles) {
			index++
			fn(p.handles[index-1], ctx)
		}
	}
	ctx.Next()
}
