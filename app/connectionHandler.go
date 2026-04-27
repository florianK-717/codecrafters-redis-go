package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"strconv"
	"strings"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	messages := make([]string, 4)
	for {
		message, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Println("Error reading message: ", err.Error())
			break
		}
		fmt.Println("Message received: " + message)
		messages = append(messages, message)
	}
	reponse := createResponse(messages)
	conn.Write(reponse)
}

func createResponse(messages []string) []byte {
	if strings.ContainsRune(messages[0], '*') {
		if strings.Contains(strings.ToLower(messages[2]), "echo") {
			var buffer bytes.Buffer
			buffer.WriteString("$")
			lengthString := strconv.Itoa(len(messages[3]))
			buffer.WriteString(lengthString)
			buffer.WriteString("\r\n")
			buffer.WriteString(messages[3])
			buffer.WriteString("\r\n")
			return buffer.Bytes()
		}
	} else if strings.ContainsRune(messages[0], '$') {
		if strings.Contains(strings.ToLower(messages[1]), "echo") {
			return []byte{}
		}
		if strings.Contains(strings.ToLower(messages[1]), "pong") {
			return []byte("+PONG\r\n")
		}
	}

	return []byte{}
}
