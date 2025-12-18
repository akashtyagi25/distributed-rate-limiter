package limiter

import (
	"sync"
	"time"
)

type Tokenbucket struct {
	capacity   float64
	tokens     float64
	refillrate float64
	lastrefill time.Time
	mu sync.Mutex
}
func NewTokenBucket(capacity,refillrate float64)*Tokenbucket{
	return &Tokenbucket{
		capacity: capacity,
		tokens: capacity,
		refillrate: refillrate,
		lastrefill: time.Now(),
	}
}
func(b *Tokenbucket)refill(){
	now:=time.Now()
	elapsed:=now.Sub(b.lastrefill).Seconds()
	b.tokens+=elapsed*b.refillrate
	if b.tokens > b.capacity{
		b.tokens=b.capacity
	}
	b.lastrefill=now
}
func(b *Tokenbucket)Allow()bool{
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	if b.tokens >=1{
		b.tokens--
		return true
	}
	return false
}
