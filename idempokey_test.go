package idempokey

import (
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time { return c.now }

func cstNow() time.Time {
	return time.Date(2026, 8, 17, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))
}

func TestNewInvalidTTL(t *testing.T) {
	_, err := New(0)
	if !errors.Is(err, ErrInvalidTTL) {
		t.Fatalf("want ErrInvalidTTL, got %v", err)
	}
}

func TestRememberFirstThenSeen(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(time.Minute, clk)
	if err != nil {
		t.Fatal(err)
	}
	seen, err := b.Remember("k")
	if err != nil || seen {
		t.Fatalf("first seen=%v err=%v", seen, err)
	}
	seen, err = b.Remember("k")
	if err != nil || !seen {
		t.Fatalf("second seen=%v err=%v", seen, err)
	}
	if !b.Seen("k") {
		t.Fatal("Seen should be true")
	}
}

func TestRememberAfterTTL(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(time.Second, clk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remember("k"); err != nil {
		t.Fatal(err)
	}
	clk.now = clk.now.Add(time.Second)
	seen, err := b.Remember("k")
	if err != nil || seen {
		t.Fatalf("after ttl seen=%v err=%v", seen, err)
	}
}

func TestSeenDoesNotRefresh(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(time.Second, clk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remember("k"); err != nil {
		t.Fatal(err)
	}
	clk.now = clk.now.Add(500 * time.Millisecond)
	if !b.Seen("k") {
		t.Fatal("still inside ttl")
	}
	clk.now = clk.now.Add(500 * time.Millisecond)
	if b.Seen("k") {
		t.Fatal("expired should be unseen")
	}
}

func TestEmptyKey(t *testing.T) {
	b, err := New(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.Remember("")
	if !errors.Is(err, ErrEmptyKey) {
		t.Fatalf("want ErrEmptyKey, got %v", err)
	}
}

func TestKeysCopyAndOrder(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(time.Minute, clk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remember("b"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remember("a"); err != nil {
		t.Fatal(err)
	}
	got := b.Keys()
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("want [a b], got %v", got)
	}
	got[0] = "zzz"
	again := b.Keys()
	if again[0] != "a" {
		t.Fatalf("internal mutated, got %v", again)
	}
}

func TestForget(t *testing.T) {
	b, err := New(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remember("k"); err != nil {
		t.Fatal(err)
	}
	b.Forget("k")
	if b.Seen("k") {
		t.Fatal("forgotten key still seen")
	}
}

func TestConcurrentRemember(t *testing.T) {
	clk := &fakeClock{now: cstNow()}
	b, err := NewWithClock(time.Minute, clk)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	falses := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			seen, err := b.Remember("k")
			if err != nil {
				t.Error(err)
				return
			}
			if !seen {
				mu.Lock()
				falses++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if falses != 1 {
		t.Fatalf("first-seen count=%d", falses)
	}
}
