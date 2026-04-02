package repo

import (
	"context"
	"time"
)

type Cache interface {
	// Put 将一个键值对存储在缓存中，并设置过期时间
	Put(ctx context.Context, key, value string, ttl time.Duration) error
	// Get 从缓存中获取指定键的值，如果键不存在或已过期，则返回错误
	Get(ctx context.Context, key string) (string, error)
}
