package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Bz-Lxt/idempokey"
)

func main() {
	b, err := idempokey.New(time.Minute)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	first, err := b.Remember("order-1")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	second, err := b.Remember("order-1")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(first, second)
}
