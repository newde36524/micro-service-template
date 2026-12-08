package producer

import (
	"context"
	"time"

	"github.com/hibiken/asynq"
)

// Producer interface
type Producer interface {
	Publish(ctx context.Context, task *asynq.Task, othersOptions ...asynq.Option) error
	DelayedPublish(ctx context.Context, task *asynq.Task, delay time.Duration, othersOptions ...asynq.Option) (string, error)
}

type ErrorHandler interface {
	HandleError(task *asynq.Task, err error)
}

type ProducerSrv struct {
	client *asynq.Client
	//错误处理器
	errorHandler ErrorHandler

	//max retry for publish times
	retryLimit int8
	//unit of second
	timeout int32
}

func NewProducer(client *asynq.Client, options ...Option) *ProducerSrv {
	p := newDefault()
	p.client = client

	for _, opt := range options {
		opt(p)
	}
	return p
}

func (p *ProducerSrv) Publish(ctx context.Context, task *asynq.Task, othersOptions ...asynq.Option) (err error) {
	_, err = p.enqueue(ctx, task, othersOptions...)
	return
}

func (p *ProducerSrv) DelayedPublish(ctx context.Context, task *asynq.Task, delay time.Duration, othersOptions ...asynq.Option) (string, error) {
	var asynqOptions []asynq.Option
	asynqOptions = append(asynqOptions, othersOptions...)
	if delay.Seconds() > 0 {
		asynqOptions = append(asynqOptions, asynq.ProcessIn(delay))
	}
	taskInfo, err := p.enqueue(ctx, task, asynqOptions...)
	if err != nil {
		return "", err
	}

	if taskInfo != nil {
		return taskInfo.ID, nil
	}

	return "", nil
}

func (p *ProducerSrv) enqueue(ctx context.Context, task *asynq.Task, othersOptions ...asynq.Option) (*asynq.TaskInfo, error) {
	var (
		err     error
		options []asynq.Option
	)

	options = append(options, asynq.MaxRetry(int(p.retryLimit)),
		asynq.Timeout(time.Duration(p.timeout)*time.Second))

	options = append(options, othersOptions...)
	var (
		taskInfo *asynq.TaskInfo
	)
	taskInfo, err = p.client.EnqueueContext(ctx, task, options...)
	if err != nil {
		if p.errorHandler != nil {
			p.errorHandler.HandleError(task, err)
		}
	}
	return taskInfo, err
}
