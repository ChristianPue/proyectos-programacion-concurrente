// Implementa el algoritmo de Agrawala para la exclusión mutua
// en un sistema distribuido utilizando TCP/IP.
// El programa solicita al usuario las direcciones de los nodos y el puerto local,
// y luego inicia un servidor que escucha mensajes de otros nodos.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"os"
	"strings"
	"time"
)

var addrs []string // direcciones de los otros nodos
var myNum int      // número de ticket del nodo

//const myAddr = "localhost:8001"

var myAddr = ""

type Info struct {
	Tipo     string
	NodeNum  int
	NodeAddr string
}

type MyInfo struct {
	contMsg  int
	first    bool
	nextNum  int
	nextAddr string
}

var canStart chan bool
var chMyInfo chan MyInfo

func main() {
	var n int
	fmt.Print("Ingrese port local:")
	myAddr, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	myAddr = fmt.Sprintf("localhost:%s", strings.TrimSpace(myAddr))

	fmt.Printf("Soy el nodo %s\n", myAddr)
	// (1) Solicitamos direcciones de los otros nodos
	fmt.Print("Ingrese cantidad de nodos: ")
	fmt.Scanf("%d\n", &n)

	addrs = make([]string, n)
	for i := range addrs {
		fmt.Printf("Port nodo %d: ", i+1)
		dirnode, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		addrs[i] = fmt.Sprintf("localhost:%s", strings.TrimSpace(dirnode))
		//fmt.Scanf("localhost:%s\n", &(addrs[i]))
	}
	// (1) fin

	// (2) generar numero aleatorio = Ticket
	rand.Seed(time.Now().UTC().UnixNano())
	myNum = rand.Intn(1000000)
	fmt.Printf("Mi número de ticket es: %d\n", myNum)

	// (2) fin

	//(3)Iniciar los canales
	canStart = make(chan bool)
	chMyInfo = make(chan MyInfo)

	// (3) fin

	//(4)Iniciar Goroutine para enviar valor inicial de MyInfo
	go func() {
		chMyInfo <- MyInfo{0, true, 1000001, ""}
	}()
	// (4) fin

	// (5) starting things off
	go func() {
		fmt.Println("Press start to begin...")
		r := bufio.NewReader(os.Stdin)
		r.ReadString('\n')
		info := Info{"SENDNUM", myNum, myAddr} //enviar número
		for _, addr := range addrs {           //notificar a todos los nodos
			go send(addr, info)
		}
	}()
	// (5) fin

	server() //modo escucha de servicio de procesamiento de mensaje Info
}
func server() {
	//host := fmt.Sprintf("%s:8001", myAddr)
	host := myAddr
	ln, _ := net.Listen("tcp", host)
	defer ln.Close()
	for {
		conn, _ := ln.Accept()
		go handle(conn)
	}
}
func handle(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	msg, _ := r.ReadString('\n')
	var info Info
	json.Unmarshal([]byte(msg), &info)
	fmt.Println(info)

	//Inicio: Lógica de exclusión mutua de Agrawala
	switch info.Tipo {
	case "SENDNUM":
		//Lógica para manejar recepción de número de ticket
		myInfo := <-chMyInfo
		// Lógica para determinar si enviar o no el permiso
		if info.NodeNum < myNum {
			//Enviar permiso inmediatamente
			myInfo.first = true
		} else if info.NodeNum > myNum {
			//No enviar permiso aún
			myInfo.nextNum = info.NodeNum
			myInfo.nextAddr = info.NodeAddr
		}
		myInfo.contMsg++ // Aumentar contador de mensajes recibidos
		// Conservar MyInfo actualizado
		go func() {
			chMyInfo <- myInfo
		}()
		// Evaluamos si el nodo ya recibió todos los mensajes
		// esperados para entrar a la sección crítica
		if myInfo.contMsg == len(addrs) {
			criticalSection()
		} else {
			canStart <- true
		}
	}
	//Fin: Lógica

}
func criticalSection() {
	fmt.Println("Nos toca iniciar!")
	//Inicio: Recibiendo MyInfo y determinar el envío del mensaje
	myInfo := <-chMyInfo
	if myInfo.nextAddr == "" {
		fmt.Println("Soy el último nodo!")
	} else {
		fmt.Printf("El siguiente nodo es %s con el ticket %d\n", myInfo.nextAddr, myInfo.nextNum)
		// Envia el mensaje de inicio
		msg := Info(Tipo: "START")
		// Notificamos al prox nodo en iniciar su SC
		send(myInfo.nextAddr, msg)
	}
	//Fin

}
func send(addr string, msg Info) {
	//remote := fmt.Sprintf("%s:8001", addr)
	remote := addr
	conn, _ := net.Dial("tcp", remote)
	defer conn.Close()
	bMsg, _ := json.Marshal(msg)
	fmt.Fprintln(conn, string(bMsg))
}
