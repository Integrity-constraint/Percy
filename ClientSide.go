package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

const (
	port = "443"
	TypE = "tcp"
)

func startClient(host string) {
	conn, err := net.Dial("tcp", host+":"+port)
	if err != nil {
		fmt.Println("Connection Error ", err.Error())
		return
	}
	defer conn.Close()
	fmt.Printf("Connected to %v", host)

	go ReadFromServer(conn)

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		texT, _ := reader.ReadString('\n')
		texT = strings.TrimSpace(texT)

		if texT == "exit" {

			break
		}

		_, err := conn.Write([]byte(texT))
		if err != nil {
			fmt.Println("Ошибка отправки:", err)
			break
		}
	}
}

func ReadFromServer(conn net.Conn) {

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)

		if err != nil {

			fmt.Println("\n Connection lost")

			os.Exit(0)
		}
		fmt.Printf("\n Server: %s\n", string(buffer[:n]))
	}
}
