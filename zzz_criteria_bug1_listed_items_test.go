package idempokey_test

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/idempokey"
)

func TestListedItemsDoNotAliasAcrossCalls(t *testing.T) {
	b, err := idempokey.New(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remember("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remember("b"); err != nil {
		t.Fatal(err)
	}
	first := b.Keys()
	second := b.Keys()
	if len(first) < 2 {
		t.Fatalf("got %v", first)
	}
	first[0] = "mutated"
	if second[0] == "mutated" {
		t.Fatalf("caller edit leaked into the other listing: %v", second)
	}
}
