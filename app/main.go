package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	//Uncomment the code below to pass the first stage
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	openConnections := make([]net.Conn, 2)

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
		}
		openConnections = append(openConnections, conn)
		for _, c := range openConnections {
			message, err := bufio.NewReader(c).ReadString('\n')
			if err != nil {
				fmt.Println("Error reading message: ", err.Error())
				continue
			}
			fmt.Println("Message received: " + message)
			Pong(c)
		}

	}
}
