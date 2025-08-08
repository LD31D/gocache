package gocache

import (
	"sync"
	"time"
)

func timeNow() time.Time {
	return time.Now()
}

type cacheItem struct {
	value any
	exp   int64
}

func (i cacheItem) isExpired() bool {
	return i.exp > 0 && timeNow().UnixNano() > i.exp
}

type Cache struct {
	mu    *sync.RWMutex
	cache map[string]cacheItem
}

func New() Cache {
	return Cache{
		mu:    &sync.RWMutex{},
		cache: make(map[string]cacheItem),
	}
}

func (c Cache) Set(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	exp := int64(0)
	if ttl > 0 {
		exp = timeNow().Add(ttl).UnixNano()
	}

	c.cache[key] = cacheItem{
		value: value,
		exp:   exp,
	}
}

func (c Cache) Get(key string) any {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.cache[key]
	if !exists {
		return nil
	}

	if item.isExpired() {
		c.Delete(key)
		return nil
	}

	return item.value
}

func (c Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.cache, key)
}
