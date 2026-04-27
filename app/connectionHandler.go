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
	reader := bufio.NewReader(conn)
	messages := []string{}
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading message: ", err.Error())
			break
		}
		fmt.Println("Message received: " + message)
		if strings.ContainsRune(message, '*') {
			msgCountStr := strings.TrimPrefix(message, "*")
			msgCountStr = strings.TrimSuffix(msgCountStr, "\r\n")
			fmt.Println(msgCountStr)
			msgCount, _ := strconv.Atoi(msgCountStr)
			fmt.Println(strconv.Itoa(msgCount))
			for i := 0; i < msgCount*2; i++ {
				message, err := reader.ReadString('\n')
				fmt.Println("Message received: " + message)
				if err != nil {
					fmt.Println("Error reading message: ", err.Error())
					break
				}
				messages = append(messages, message)
			}
		} else {
			message, err := reader.ReadString('\n')
			fmt.Println("Message received: " + message)
			if err != nil {
				fmt.Println("Error reading message: ", err.Error())
				break
			}
			messages = append(messages, message)
		}
		reponse := createResponse(messages)
		conn.Write(reponse)
	}
}

func createResponse(messages []string) []byte {
	if strings.Contains(strings.ToLower(messages[1]), "echo") {
		if len(messages) > 2 {
			var buffer bytes.Buffer
			buffer.WriteString("$")
			lengthString := strconv.Itoa(len(strings.TrimSuffix(messages[3], "\r\n")))
			buffer.WriteString(lengthString)
			buffer.WriteString("\r\n")
			buffer.WriteString(messages[3])
			buffer.WriteString("\r\n")
			return buffer.Bytes()
		} else {
			return []byte{}
		}
	}
	if strings.Contains(strings.ToLower(messages[1]), "ping") {
		return []byte("+PONG\r\n")
	}

	return []byte{}
}
