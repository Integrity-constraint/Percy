package main

import (
	"fmt"
	"log"
	"net"
	"time"
)

const (
	Host = "0.0.0.0"
	Port = "8080"
	Type = "tcp"
)

func startServer() {
	listen, err := net.Listen(Type, Host+":"+Port)
	if err != nil {
		log.Fatal("Server listen error:", err)
	}
	defer listen.Close()

	fmt.Printf("Server listening on %s:%s\n", Host, Port)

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

	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		log.Println("Read error:", err)
		return
	}

	message := string(buffer[:n])
	currentTime := time.Now().Format(time.ANSIC)
	response := fmt.Sprintf("Получено: %s. Время: %s", message, currentTime)

	_, err = conn.Write([]byte(response))
	if err != nil {
		log.Println("Write error:", err)
	}
}
