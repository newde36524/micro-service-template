package lock

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

var DefaultExpireSecond int64 = 30

type RedisLock struct {
	*redis.Redis
	raw          *redis.RedisLock
	ExpireSecond int64
}

func NewRedisLock(r *redis.Redis, key string, opts ...RedisLockOption) *RedisLock {
	raw := redis.NewRedisLock(r, key)
	result := &RedisLock{
		Redis:        r,
		raw:          raw,
		ExpireSecond: DefaultExpireSecond,
	}
	for _, opt := range opts {
		opt(result)
	}
	return result
}

func (r *RedisLock) TryLock(ctx context.Context) (bool, error) {
	return r.raw.AcquireCtx(ctx)
}

func (r *RedisLock) Unlock(ctx context.Context) (bool, error) {
	unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	return r.raw.ReleaseCtx(unlockCtx)
}

type RedisLockOption func(*RedisLock)

func WithExpireSecond(expireSecond int64) RedisLockOption {
	return func(r *RedisLock) {
		r.ExpireSecond = expireSecond
	}
}
