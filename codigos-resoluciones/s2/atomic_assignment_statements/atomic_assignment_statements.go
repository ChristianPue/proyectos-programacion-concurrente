package main

import (
	"fmt"
	"sync"
)

var (
	n  int
	mu sync.Mutex
	wg sync.WaitGroup
)

func p() {
	defer wg.Done()
	mu.Lock()
	n = n + 1
	mu.Unlock()
}

func q() {
	defer wg.Done()
	mu.Lock()
	n = n + 1
	mu.Unlock()
}

func main() {
	wg.Add(2)

	go p()
	go q()

	wg.Wait()

	fmt.Printf("El valor final de n es %d\n", n)
}
