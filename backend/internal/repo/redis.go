package repo

import (
    "context"
    "os"
    "sync"
    "time"

    "github.com/redis/go-redis/v9"
)

// CacheStore defines the interface for caching work‑item state.
type CacheStore interface {
    Set(key, value string, ttl time.Duration)
    Get(key string) (string, bool)
    Delete(key string)
}

// InMemoryCache provides a hot‑path cache for work‑item state.
type InMemoryCache struct {
    mu    sync.RWMutex
    store map[string]CacheEntry
}

type CacheEntry struct {
    value     string
    expiresAt time.Time
}

// NewCache creates a fresh empty cache.
func NewCache() CacheStore {
    if addr := os.Getenv("REDIS_ADDR"); addr != "" {
        return NewRedisCache(addr)
    }
    return &InMemoryCache{store: make(map[string]CacheEntry)}
}

func (c *InMemoryCache) Set(key, value string, ttl time.Duration) {
    c.mu.Lock()
    defer c.mu.Unlock()
    entry := CacheEntry{value: value}
    if ttl > 0 {
        entry.expiresAt = time.Now().Add(ttl)
    }
    c.store[key] = entry
}

func (c *InMemoryCache) Get(key string) (string, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    entry, ok := c.store[key]
    if !ok {
        return "", false
    }
    if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
        c.mu.RUnlock()
        c.mu.Lock()
        delete(c.store, key)
        c.mu.Unlock()
        c.mu.RLock()
        return "", false
    }
    return entry.value, true
}

func (c *InMemoryCache) Delete(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    delete(c.store, key)
}

// RedisCache implements CacheStore with Redis backend.
type RedisCache struct {
    client *redis.Client
    ctx    context.Context
}

func NewRedisCache(addr string) CacheStore {
    client := redis.NewClient(&redis.Options{Addr: addr})
    return &RedisCache{client: client, ctx: context.Background()}
}

func (c *RedisCache) Set(key, value string, ttl time.Duration) {
    var expiration time.Duration
    if ttl > 0 {
        expiration = ttl
    } else {
        expiration = 0
    }
    c.client.Set(c.ctx, key, value, expiration)
}

func (c *RedisCache) Get(key string) (string, bool) {
    val, err := c.client.Get(c.ctx, key).Result()
    if err != nil {
        return "", false
    }
    return val, true
}

func (c *RedisCache) Delete(key string) {
    c.client.Del(c.ctx, key)
}
