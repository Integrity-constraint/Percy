package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run . server - start server")
		fmt.Println("  go run . client - start client")
		return
	}

	switch os.Args[1] {
	case "server":
		startServer()
	case "client":
		fmt.Println("Enter host ip")
		var host string
		fmt.Scan(&host)
		startClient(host)
	default:
		fmt.Println("Unknown command:", os.Args[1])
	}

}
