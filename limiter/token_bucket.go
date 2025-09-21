package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type TokenBucketConfig struct {
	Capacity   int64         // max tokens
	RefillRate float64       // tokens per second
	Prefix     string        // redis key prefix
	TTL        time.Duration // minimum TTL for the key
}

type TokenBucketLimiter struct {
	rdb  *redis.Client
	conf TokenBucketConfig
}

func NewTokenBucketLimiter(rdb *redis.Client, conf TokenBucketConfig) *TokenBucketLimiter {
	if conf.Prefix == "" {
		conf.Prefix = "rl"
	}
	if conf.TTL <= 0 {
		conf.TTL = time.Hour
	}
	return &TokenBucketLimiter{rdb: rdb, conf: conf}
}

var tokenBucketScript = redis.NewScript(`
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_per_ms = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local ttl_ms = tonumber(ARGV[4])

local data = redis.call("HMGET", key, "tokens", "ts")
local tokens = tonumber(data[1])
local ts = tonumber(data[2])

if tokens == nil or ts == nil then
  tokens = capacity
  ts = now
else
  local delta = now - ts
  if delta > 0 then
    local refill = delta * refill_per_ms
    tokens = math.min(capacity, tokens + refill)
    ts = now
  end
end

local allowed = 0
if tokens >= 1 then
  tokens = tokens - 1
  allowed = 1
end

redis.call("HMSET", key, "tokens", tokens, "ts", ts)
redis.call("PEXPIRE", key, ttl_ms)

local retry_after_ms = 0
if allowed == 0 then
  retry_after_ms = math.ceil((1 - tokens) / refill_per_ms)
  if retry_after_ms < 0 then retry_after_ms = 0 end
end

return {allowed, tokens, retry_after_ms}
`)

// Allow returns: (allowed, remaining, retryAfter, error)
func (l *TokenBucketLimiter) Allow(ctx context.Context, key string) (bool, int64, time.Duration, error) {
	nowMs := time.Now().UTC().UnixMilli()
	ttlMs := l.conf.TTL.Milliseconds()
	refillPerMs := l.conf.RefillRate / 1000.0
	fullKey := l.conf.Prefix + ":" + key

	res, err := tokenBucketScript.Run(ctx, l.rdb, []string{fullKey},
		l.conf.Capacity, refillPerMs, nowMs, ttlMs).Result()
	if err != nil {
		return false, 0, 0, err
	}

	arr := res.([]interface{})
	allowed := arr[0].(int64) == 1
	var remaining int64
	switch v := arr[1].(type) {
	case float64:
		if v < 0 {
			v = 0
		}
		remaining = int64(v)
	case int64:
		if v < 0 {
			v = 0
		}
		remaining = v
	default:
		remaining = 0
	}
	retryAfterMs := arr[2].(int64)

	return allowed, remaining, time.Duration(retryAfterMs) * time.Millisecond, nil
}
