package main

import "fmt"

func funcioncita() string {
	var output = "reproductor masculino"
	return output
}

func main() {
	// Primer "Hola perros" en acción xd
	fmt.Print("Hola perros :D ñañañaña\n")

	// String (Cadenas)
	var name = "carboncito"
	var numerito int = 2

	for i := 0; i < 10; i++ {
		fmt.Print("i:", i)
	}

	palabrita := funcioncita()

	fmt.Print("Vas a caer ", name, ", vas a caer!!\n")
	fmt.Print("Ella quiere ", palabrita, ", ", palabrita, ", ", palabrita, "!!")
	fmt.Print("\nNumero: ", numerito)
}
