package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const luaTokenBucket = `
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_per_sec = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local data = redis.call('HMGET', key, 'tokens', 'ts')
local tokens = tonumber(data[1])
local ts = tonumber(data[2])

if tokens == nil then
  tokens = capacity
  ts = now
else
  local delta = math.max(0, now - ts)
  local refill = (delta / 1000) * refill_per_sec
  tokens = math.min(capacity, tokens + refill)
  ts = now
end

if tokens >= 1 then
  tokens = tokens - 1
  redis.call('HMSET', key, 'tokens', tokens, 'ts', ts)
  redis.call('PEXPIRE', key, 120000)
  return {1, 0}
end

local retry_after = math.ceil((1 - tokens) / refill_per_sec)
redis.call('HMSET', key, 'tokens', tokens, 'ts', ts)
redis.call('PEXPIRE', key, 120000)
return {0, retry_after}
`

type Limiter struct {
	rdb          *redis.Client
	keyPrefix    string
	capacity     int
	refillPerMin int
}

func NewLimiter(rdb *redis.Client, keyPrefix string, capacity, refillPerMin int) *Limiter {
	return &Limiter{
		rdb:          rdb,
		keyPrefix:    keyPrefix,
		capacity:     capacity,
		refillPerMin: refillPerMin,
	}
}

func (l *Limiter) Check(ctx context.Context, id string) (bool, int, error) {
	refillPerSec := float64(l.refillPerMin) / 60.0
	res, err := l.rdb.Eval(
		ctx,
		luaTokenBucket,
		[]string{fmt.Sprintf("%s%s", l.keyPrefix, id)},
		l.capacity,
		refillPerSec,
		time.Now().UnixMilli(),
	).Result()
	if err != nil {
		return true, 0, err
	}

	arr, ok := res.([]interface{})
	if !ok || len(arr) != 2 {
		return true, 0, nil
	}

	allowed, ok := arr[0].(int64)
	if !ok {
		allowed = 1
	}
	retryAfter, ok := arr[1].(int64)
	if !ok {
		retryAfter = 0
	}

	return allowed == 1, int(retryAfter), nil
}
