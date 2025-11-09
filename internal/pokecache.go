package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt	time.Time
	val			[]byte
}

type Cache struct {
	data	map[string]cacheEntry
	mu			sync.Mutex
	ttl			time.Duration
}

func NewCache(ttl time.Duration) *Cache {
    c := &Cache{
        data: make(map[string]cacheEntry),
        ttl:  ttl,
    }
    go c.reapLoop()
    return c
}


func (c *Cache) Add(key string, val []byte) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = cacheEntry{
        createdAt: time.Now(),
        val:       val,
    }
}

func (c *Cache) Get(key string) ([]byte, bool) {
    c.mu.Lock()
    defer c.mu.Unlock()
    entry, ok := c.data[key]
    if !ok {
        return nil, false
    }
    return entry.val, true
}


func (c *Cache) reapLoop() {
    ticker := time.NewTicker(c.ttl)
    defer ticker.Stop()

    for range ticker.C {
        c.mu.Lock()
        now := time.Now()
        for k, entry := range c.data {
            if now.Sub(entry.createdAt) > c.ttl {
                delete(c.data, k)
            }
        }
        c.mu.Unlock()
    }
}
