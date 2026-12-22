package pricecache

import (
	"sync"
	"testing"
	"time"
)

func TestGetExpired(t *testing.T) {
	c := New(time.Nanosecond)
	c.Set("BTC", 100)
	time.Sleep(time.Millisecond)
	if _, ok := c.Get("BTC"); ok {
		t.Fatal("expired price returned")
	}
}

func TestConcurrentGet(t *testing.T) {
	c := New(time.Minute)
	c.Set("BTC", 100)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if p, ok := c.Get("BTC"); !ok || p != 100 {
				t.Errorf("got %v, %v", p, ok)
			}
		}()
	}
	wg.Wait()
}
