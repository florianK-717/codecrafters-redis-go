package main

import (
	"bufio"
	"fmt"
	"net"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	for {
		message, err := bufio.NewReader(conn).ReadString('\n')
		fmt.Println("Error reading message: ", err.Error())
		if err != nil {
			continue
		}
		fmt.Println("Message received: " + message)
		SendPong(conn)
	}
}
