package limit

import (
	"context"
	_ "embed"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type FrequencyLimiting struct {
	*redis.Redis
	Count     int64 //频次
	CycleTime int64 //周期,毫秒
}

func NewFrequencyLimiting(r *redis.Redis, count, cycleTime int64) *FrequencyLimiting {
	return &FrequencyLimiting{
		Redis:     r,
		Count:     count,
		CycleTime: cycleTime,
	}
}

var (
	//go:embed limit.lua
	limitLuaScript string
	limitCmd       = redis.NewScript(limitLuaScript)
)

// Access 超过周期内访问次数,返回false
func (f *FrequencyLimiting) Access(ctx context.Context, key string) (bool, error) {
	reply, err := f.ScriptRunCtx(ctx, limitCmd, []string{key}, f.Count, f.CycleTime)
	if err != nil {
		return false, err
	}
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if reply == nil {
		return false, nil
	}
	resp, ok := reply.(string)
	if ok && resp != "OK" {
		return false, nil
	}
	return true, nil
}
