package cache

import (
	"sync"
	"time"
)

type entry struct {
	data      interface{}
	expiresAt time.Time
}

// Cache is a simple in-memory cache with TTL
type Cache struct {
	mu      sync.RWMutex
	items   map[string]*entry
	ttlMin  int
}

// New creates a new Cache with the given TTL in minutes
func New(ttlMinutes int) *Cache {
	c := &Cache{
		items:  make(map[string]*entry),
		ttlMin: ttlMinutes,
	}
	// Start cleanup goroutine
	go c.cleanup()
	return c
}

// Get retrieves an item from the cache
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.items[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(e.expiresAt) {
		return nil, false
	}
	return e.data, true
}

// Set stores an item in the cache
func (c *Cache) Set(key string, data interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = &entry{
		data:      data,
		expiresAt: time.Now().Add(time.Duration(c.ttlMin) * time.Minute),
	}
}

func (c *Cache) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for k, v := range c.items {
			if now.After(v.expiresAt) {
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}
