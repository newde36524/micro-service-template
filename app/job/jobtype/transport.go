package jobtype

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

func newAsynqTask(typename string, v any, opts ...asynq.Option) (*asynq.Task, error) {
	payload, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	task := asynq.NewTask(typename, payload, opts...)
	return task, nil
}

func UnmarshalTask(task *asynq.Task, v any) error {
	return json.Unmarshal(task.Payload(), v)
}
