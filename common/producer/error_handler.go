package producer

import (
	"github.com/hibiken/asynq"
)

type DefaultErrorHandler struct{}

func (eh *DefaultErrorHandler) HandleError(_ *asynq.Task, _ error) {
}
