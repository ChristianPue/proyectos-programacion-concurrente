package main

import "fmt"

var n int

func p() {
	n = 1
}

func q() {
	n = 2
}

func main() {
	n = 0

	// Ejecutar secuencialmente: primero p(), luego q()
	p()
	q()

	fmt.Printf("El valor final de n es %d\n", n)
}
