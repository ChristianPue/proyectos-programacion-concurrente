package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hola mundito :D")

	// Cálculo de área
	// Variables:
	var height = 12.65
	var weight = 19

	var res = float64(weight) * height

	fmt.Println("Resultado:", res)

	// Arreglos
	arr := [...]int{1, 2, 3, 4}

	for i := 0; i < len(arr); i++ {
		fmt.Println("i:", arr[i])
	}

	for i := 0; i < len(arr); i++ {
		fmt.Printf("\nEl número de la posición %v es %v", i, arr[i])
	}
}
