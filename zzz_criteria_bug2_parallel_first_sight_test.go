package idempokey_test

import (
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/idempokey"
)

func TestParallelReconcileOnlyOneFirstSight(t *testing.T) {
	b, err := idempokey.New(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	firsts := 0
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			<-start
			seen, err := b.Claim("k")
			if err != nil {
				t.Error(err)
				return
			}
			if !seen {
				mu.Lock()
				firsts++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	if firsts != 1 {
		t.Fatalf("first-seen count=%d want 1", firsts)
	}
}
