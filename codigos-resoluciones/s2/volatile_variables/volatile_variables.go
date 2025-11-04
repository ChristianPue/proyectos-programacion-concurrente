package main

import (
	"fmt"
	"sync"
)

var (
	mu sync.Mutex
	wg sync.WaitGroup
)

func p(n *int) {
	defer wg.Done()
	// p1: n <- some expression
	mu.Lock()
	*n = 10
	mu.Unlock()

	// p2: computation not using n
	tmp := 0
	for i := 0; i < 1000; i++ {
		tmp = tmp + 1
	}
	_ = tmp

	// p3: local1 <- (n + 5) * 7
	mu.Lock()
	localN1 := *n
	mu.Unlock()
	local1 := (localN1 + 5) * 7

	// p4: local2 <- n + 5
	mu.Lock()
	localN2 := *n
	mu.Unlock()
	local2 := (localN2 + 5) * 7

	// p5: n <- local1 * local2
	mu.Lock()
	*n = local1 * local2
	mu.Unlock()
}

func q(n *int) {
	defer wg.Done()
	// q1: local <- n + 6
	mu.Lock()
	local := *n + 6
	mu.Unlock()
	_ = local
}

func main() {
	n := 0

	wg.Add(2)
	go p(&n)
	go q(&n)
	wg.Wait()

	fmt.Printf("El valor final de n es %d\n", n)
}
