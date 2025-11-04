package main

import (
	"fmt"
	"sync"
	"time"
)

type Sala struct {
	mutex            sync.Mutex
	estudianteEnSala bool
	becarioEnSala    bool
}

func estudiante(id int, horasEstudio int, sala *Sala, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("Estudiante %d quiere ingresar a la sala\n", id)

	sala.mutex.Lock()
	for sala.becarioEnSala {
		sala.mutex.Unlock()
		time.Sleep(100 * time.Millisecond) // Espera antes de intentar nuevamente
		sala.mutex.Lock()
	}

	sala.estudianteEnSala = true
	sala.mutex.Unlock()

	fmt.Printf("Estudiante %d ingresó a la sala por %d horas\n", id, horasEstudio)
	time.Sleep(time.Duration(horasEstudio) * time.Second)

	sala.mutex.Lock()
	sala.estudianteEnSala = false
	sala.mutex.Unlock()

	fmt.Printf("Estudiante %d salió de la sala\n", id)
}

func becario(id int, horasTrabajo int, sala *Sala, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("Becario %d quiere ingresar a la sala\n", id)

	sala.mutex.Lock()
	for sala.estudianteEnSala {
		sala.mutex.Unlock()
		time.Sleep(100 * time.Millisecond) // Espera antes de intentar nuevamente
		sala.mutex.Lock()
	}

	sala.becarioEnSala = true
	sala.mutex.Unlock()

	fmt.Printf("Becario %d ingresó a la sala por %d horas\n", id, horasTrabajo)
	time.Sleep(time.Duration(horasTrabajo) * time.Second)

	sala.mutex.Lock()
	sala.becarioEnSala = false
	sala.mutex.Unlock()

	fmt.Printf("Becario %d salió de la sala\n", id)
}

func main() {
	var wg sync.WaitGroup
	sala := &Sala{}

	// Configurar tiempos en la sala
	horasEstudiante := 2
	horasBecario := 3

	fmt.Println("=== INICIO DE ACTIVIDADES EN LA SALA DE LECTURA ===")

	wg.Add(2)

	// Iniciar el estudiante
	go estudiante(1, horasEstudiante, sala, &wg)

	// Esperar un poco antes de iniciar el becario
	time.Sleep(500 * time.Millisecond)

	// Iniciar el becario
	go becario(1, horasBecario, sala, &wg)

	// Esperar a que ambos terminen
	wg.Wait()

	fmt.Println("=== FIN DE ACTIVIDADES EN LA SALA DE LECTURA ===")
}
