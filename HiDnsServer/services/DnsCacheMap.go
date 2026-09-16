package services

import (
	"sort"
	"sync"
	"time"
)

// ttlCache 带绝对过期时间的并发安全缓存。
// cache2go 的 Value() 会滑动续期，热 key 永不过期，不适合 DNS 应答缓存按记录 TTL 失效的语义，
// 因此 DNS 转发缓存与日志去重改用本实现。
type ttlCache[T any] struct {
	mu         sync.Mutex
	entries    map[string]ttlCacheEntry[T]
	maxEntries int
}

type ttlCacheEntry[T any] struct {
	data      T
	expiresAt time.Time
}

func newTTLCache[T any](maxEntries int) *ttlCache[T] {
	return &ttlCache[T]{
		entries:    make(map[string]ttlCacheEntry[T]),
		maxEntries: maxEntries,
	}
}

func (c *ttlCache[T]) get(key string) (T, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]
	if !ok {
		var zero T
		return zero, false
	}

	if time.Now().After(entry.expiresAt) {
		delete(c.entries, key)
		var zero T
		return zero, false
	}

	return entry.data, true
}

func (c *ttlCache[T]) put(key string, data T, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.putLocked(key, data, ttl)
}

// getOrPut 若 key 不存在或已过期则写入并返回 true；仍有效则返回 false（用于去重）
func (c *ttlCache[T]) getOrPut(key string, data T, ttl time.Duration) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if entry, ok := c.entries[key]; ok && time.Now().Before(entry.expiresAt) {
		return false
	}

	c.putLocked(key, data, ttl)
	return true
}

// 调用方需持有 c.mu
func (c *ttlCache[T]) putLocked(key string, data T, ttl time.Duration) {
	c.entries[key] = ttlCacheEntry[T]{data: data, expiresAt: time.Now().Add(ttl)}

	if len(c.entries) > c.maxEntries {
		c.sweepLocked()
	}
}

// 调用方需持有 c.mu：清理过期项，仍超限时按过期时间从早到晚淘汰
func (c *ttlCache[T]) sweepLocked() {
	now := time.Now()
	for key, entry := range c.entries {
		if now.After(entry.expiresAt) {
			delete(c.entries, key)
		}
	}

	if len(c.entries) <= c.maxEntries {
		return
	}

	type keyExpiry struct {
		key       string
		expiresAt time.Time
	}
	all := make([]keyExpiry, 0, len(c.entries))
	for k, e := range c.entries {
		all = append(all, keyExpiry{key: k, expiresAt: e.expiresAt})
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].expiresAt.Before(all[j].expiresAt)
	})
	for _, item := range all {
		if len(c.entries) <= c.maxEntries {
			break
		}
		delete(c.entries, item.key)
	}
}
