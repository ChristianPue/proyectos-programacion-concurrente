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
	temp := n    // p1: temp <- n
	n = temp + 1 // p2: n <- temp
	mu.Unlock()
}

func q() {
	defer wg.Done()
	mu.Lock()
	temp := n    // q1: temp <- n
	n = temp + 1 // q2: n <- temp
	mu.Unlock()
}

func main() {
	wg.Add(2)
	go p()
	go q()
	wg.Wait()

	fmt.Printf("El valor final de n es %d\n", n)
}
