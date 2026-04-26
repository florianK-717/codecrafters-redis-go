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
		if err != nil {
			fmt.Println("Error reading message: ", err.Error())
			continue
		}
		fmt.Println("Message received: " + message)
		SendPong(conn)
	}
}
