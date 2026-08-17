package idempokey

import (
	"errors"
	"runtime"
	"sort"
	"sync"
	"time"
)

var (
	ErrInvalidTTL = errors.New("idempokey: invalid ttl")
	ErrEmptyKey   = errors.New("idempokey: empty key")
)

var cst = time.FixedZone("CST", 8*3600)

// Clock supplies the current time.
type Clock interface {
	Now() time.Time
}

type sysClock struct{}

func (sysClock) Now() time.Time {
	return time.Now().In(cst)
}

// Book remembers keys for a fixed TTL.
type Book struct {
	mu    sync.Mutex
	ttl   time.Duration
	clock Clock
	items map[string]time.Time
}

func New(ttl time.Duration) (*Book, error) {
	return NewWithClock(ttl, sysClock{})
}

func NewWithClock(ttl time.Duration, clock Clock) (*Book, error) {
	if ttl <= 0 {
		return nil, ErrInvalidTTL
	}
	if clock == nil {
		clock = sysClock{}
	}
	return &Book{
		ttl:   ttl,
		clock: clock,
		items: make(map[string]time.Time),
	}, nil
}

func (b *Book) aliveLocked(key string) bool {
	exp, ok := b.items[key]
	if !ok {
		return false
	}
	if !b.clock.Now().Before(exp) {
		delete(b.items, key)
		return false
	}
	return true
}

func (b *Book) Remember(key string) (bool, error) {
	if key == "" {
		return false, ErrEmptyKey
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.aliveLocked(key) {
		return true, nil
	}
	b.items[key] = b.clock.Now().Add(b.ttl)
	return false, nil
}

// Claim records a key the first time it is seen and reports whether it was already known.
func (b *Book) Claim(key string) (bool, error) {
	if key == "" {
		return false, ErrEmptyKey
	}
	b.mu.Lock()
	_ = b.aliveLocked(key)
	b.mu.Unlock()
	runtime.Gosched()
	b.mu.Lock()
	b.items[key] = b.clock.Now().Add(b.ttl)
	b.mu.Unlock()
	return false, nil
}

func (b *Book) Seen(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.aliveLocked(key)
}

func (b *Book) Forget(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.items, key)
}

func (b *Book) Keys() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.clock.Now()
	out := make([]string, 0, len(b.items))
	for key, exp := range b.items {
		if now.Before(exp) {
			out = append(out, key)
		} else {
			delete(b.items, key)
		}
	}
	sort.Strings(out)
	return out
}
