package main

import (
	"fmt"
	"net"
	"os"
)

const (
	host = "localhost"
	port = "8080"
	TypE = "tcp"
)

func startClient() {
	tcpServer, err := net.ResolveTCPAddr(TypE, host+":"+port)
	if err != nil {
		fmt.Println("ResolveTCPAddr error:", err.Error())
		os.Exit(1)
	}

	conn, err := net.DialTCP("tcp", nil, tcpServer)
	if err != nil {
		fmt.Println("DialTCP error:", err.Error())
		os.Exit(1)
	}
	defer conn.Close()

	var message string
	fmt.Scan(&message)

	_, err = conn.Write([]byte(message))
	if err != nil {
		fmt.Println("Write error:", err.Error())
		os.Exit(1)
	}

	received := make([]byte, 1024)
	n, err := conn.Read(received)
	if err != nil {
		fmt.Println("Read error:", err.Error())
		os.Exit(1)
	}

	fmt.Println("Received:", string(received[:n]))
}
