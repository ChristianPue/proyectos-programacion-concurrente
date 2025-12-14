package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// var localAddr string // su propia IP aquí
var localAddr string

const (
	cnum = iota // iota genera valores en secuencia y se reinicia en cada bloque const
	opa
	opb
)

type tmsg struct {
	Code int
	Addr string
	Op   int
}

// Las IP de los demás participantes acá, todos deberían usar el puerto 8000
var addrs []string          // Bitácora de direcciones
var chInfo chan map[string]int // Mapa que guardará el puerto de cada nodo y su valor
var chOpc chan int             // Canal para tener el valor que el nodo seleccionó

func main() {
	var opc int
	var strOpc string
	var n int

	fmt.Print("Ingrese port local:")
	localAddr, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	localAddr = fmt.Sprintf("localhost:%s", strings.TrimSpace(localAddr))
	fmt.Printf("Soy el nodo %s\n", localAddr)

	// (1) Solicitamos direcciones de los otros nodos
	fmt.Print("Ingrese cantidad de nodos: ")
	fmt.Scanf("%d\n", &n)
	addrs = make([]string, n)

	for i := range addrs {
		fmt.Printf("Port nodo %d: ", i+1)
		dirnode, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		addrs[i] = fmt.Sprintf("localhost:%s", strings.TrimSpace(dirnode))
		// fmt.Scanf("localhost:%s\n", &(addrs[i]))
	}

	fmt.Println(addrs) // Imprimir la bitácora

	// Inicializar los canales
	chInfo = make(chan map[string]int)
	chOpc = make(chan int)

	go func() { chInfo <- map[string]int{} }() // mensaje inicio
	go server()                                // servicio de escucha de recepción de mensajes

	time.Sleep(time.Millisecond * 100) // Tiempo de espera

	for {
		fmt.Print("Your option [A(1) - B(2)]: ")
		// fmt.Scanf("%d\n", &opc)
		strOpc, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		strOpc = strings.TrimSpace(strOpc)
		opc, _ = strconv.Atoi(strOpc) // Convertimos la opción a valor numérico

		msg := tmsg{cnum, localAddr, opc} // armado de mensaje con la votación del nodo

		for _, addr := range addrs { // notificar a todos los nodos el mensaje armado
			send(addr, msg)
		}
	}
}

func server() {
	if ln, err := net.Listen("tcp", localAddr); err != nil {
		log.Panicln("Can't start listener on", localAddr)
	} else {
		defer ln.Close()
		fmt.Println("Listening on", localAddr)
		for {
			if conn, err := ln.Accept(); err != nil {
				log.Println("Can't accept", conn.RemoteAddr())
			} else {
				go handle(conn)
			}
		}
	}
}

func handle(conn net.Conn) {
	defer conn.Close()

	dec := json.NewDecoder(conn)
	var msg tmsg
	if err := dec.Decode(&msg); err != nil {
		log.Println("Can't decode from", conn.RemoteAddr())
	} else {
		fmt.Println(msg)
		switch msg.Code {
		case cnum:
			concensus(conn, msg) // aplicando el consenso
		}
	}
}

func concensus(conn net.Conn, msg tmsg) {
	// Inicio: Aplicando lógica de consenso
	info := <-chInfo
	info[msg.Addr] = msg.Op // Almacenar la votación de cada nodo de la red

	// Evaluamos si ya nos llegó la totalidad de mensajes
	if len(info) == len(addrs) {
		ca, cb := 0, 0 // Contadores de opción A y opción B
		for _, op := range info {
			if op == opa {
				ca++
			} else {
				cb++
			}
		}

		if ca > cb {
			fmt.Println("Opción ganadora: A")
		} else {
			fmt.Println("Opción ganadora: B")
		}

		// Limpiamos info
		info = map[string]int{}
	}

	// Enviar info a su canal
	go func() {
		chInfo <- info
	}()
	// Fin
}

func send(remoteAddr string, msg tmsg) {
	if conn, err := net.Dial("tcp", remoteAddr); err != nil {
		log.Println("Can't dial", remoteAddr)
	} else {
		defer conn.Close()
		fmt.Println("Sending to", remoteAddr)
		enc := json.NewEncoder(conn)
		enc.Encode(msg)
	}
}