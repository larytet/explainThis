package pricecache

import (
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
