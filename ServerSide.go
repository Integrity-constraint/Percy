package main

import (
	"fmt"
	"log"
	"net"
)

const (
	Host = "0.0.0.0"
	Port = "443"
	Type = "tcp"
)

func startServer() {
	listen, err := net.Listen(Type, Host+":"+Port)
	if err != nil {
		log.Fatal("Server listen error:", err)
	}
	defer listen.Close()

	fmt.Printf("Server listening on %s:%s\n", Host, Port)
	adress, _ := net.InterfaceAddrs()
	fmt.Printf("Available IPs: \n")
	for _, adr := range adress {
		fmt.Printf(" -%s\n", adr)
	}
	for {
		conn, err := listen.Accept()
		if err != nil {
			log.Println("Accept error:", err)
			continue
		}
		go handleRequest(conn)
	}
}

func handleRequest(conn net.Conn) {
	defer conn.Close()

	fmt.Printf("Client Connected %s\n", conn.RemoteAddr())

	for {
		buffer := make([]byte, 1024)
		n, err := conn.Read(buffer)
		if err != nil {
			fmt.Print("Client Error, disconnecting %s", conn.RemoteAddr())
			return
		}

		message := string(buffer[:n])
		fmt.Printf("Received from %s: %s \n", conn.RemoteAddr(), message)

		fmt.Sprintf("Response: %s", message)
		if err != nil {
			fmt.Print("Sending error %s", conn.RemoteAddr())
			return
		}
	}
}
