package main

import (
	"fmt"
	"sync"
	"time"
)

func procesoA(aArrived, bArrived *sync.WaitGroup, id int) {
	fmt.Printf("Proceso A%d: ejecutando A1\n", id)
	time.Sleep(time.Duration(100) * time.Millisecond) // Simular trabajo A1

	// Señalar que A ha llegado
	fmt.Printf("Proceso A%d: señalizando llegada\n", id)
	aArrived.Done() // Equivale a aArrived.signal()

	// Esperar a que B llegue
	fmt.Printf("Proceso A%d: esperando a B\n", id)
	bArrived.Wait() // Equivale a bArrived.wait()

	fmt.Printf("Proceso A%d: ejecutando A2\n", id)
	time.Sleep(time.Duration(100) * time.Millisecond) // Simular trabajo A2
}

func procesoB(aArrived, bArrived *sync.WaitGroup, id int) {
	fmt.Printf("Proceso B%d: ejecutando B1\n", id)
	time.Sleep(time.Duration(150) * time.Millisecond) // Simular trabajo B1

	// Señalar que B ha llegado
	fmt.Printf("Proceso B%d: señalizando llegada\n", id)
	bArrived.Done() // Equivale a bArrived.signal()

	// Esperar a que A llegue
	fmt.Printf("Proceso B%d: esperando a A\n", id)
	aArrived.Wait() // Equivale a aArrived.wait()

	fmt.Printf("Proceso B%d: ejecutando B2\n", id)
	time.Sleep(time.Duration(100) * time.Millisecond) // Simular trabajo B2
}

func main() {
	fmt.Println("=== RENDEZVOUS PROBLEM - DOS PROCESOS ===")

	// Crear múltiples pares de procesos para demostrar
	for i := 1; i <= 3; i++ {
		var aArrived, bArrived sync.WaitGroup

		// Inicializar los WaitGroups con contador 1
		aArrived.Add(1)
		bArrived.Add(1)

		fmt.Printf("\n--- Ejecución %d ---\n", i)

		// Ejecutar los procesos concurrentemente
		go procesoA(&aArrived, &bArrived, i)
		go procesoB(&aArrived, &bArrived, i)

		// Esperar a que ambos procesos terminen
		time.Sleep(1 * time.Second)
	}

	fmt.Println("\n=== TODOS LOS PROCESOS COMPLETADOS ===")
}
