// Package pricecache keeps recent prices in memory for a short time.
package pricecache

import (
	"sync"
	"time"
)

type entry struct {
	price   float64
	expires time.Time
}

// Cache is safe for concurrent use.
type Cache struct {
	mu    sync.RWMutex
	ttl   time.Duration
	items map[string]entry
}

func New(ttl time.Duration) *Cache {
	return &Cache{ttl: ttl, items: make(map[string]entry)}
}

// Get returns the cached price, or false if it is missing or expired.
func (c *Cache) Get(symbol string) (float64, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	e, ok := c.items[symbol]
	if !ok {
		return 0, false
	}
	if time.Now().After(e.expires) {
		delete(c.items, symbol)
		return 0, false
	}
	return e.price, true
}

// Set stores a price for one TTL.
func (c *Cache) Set(symbol string, price float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[symbol] = entry{price: price, expires: time.Now().Add(c.ttl)}
}

// Len returns the number of stored prices, expired ones included.
func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}
