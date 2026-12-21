package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	keys := make(map[string]string)
	for {
		messages := []string{}
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading message: ", err.Error())
			break
		}
		fmt.Println("Message received: " + message)
		if strings.ContainsRune(message, '*') {
			msgCountStr := strings.TrimPrefix(message, "*")
			msgCountStr = strings.TrimSuffix(msgCountStr, "\r\n")
			msgCount, _ := strconv.Atoi(msgCountStr)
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
		reponse := createResponse(messages, keys)
		conn.Write(reponse)
	}
}

func createResponse(messages []string, keys map[string]string) []byte {
	if len(messages) < 2 {
		return []byte{}
	}
	command := strings.ToUpper(strings.TrimSpace(messages[1]))

	switch command {
	case "PING":
		return handlePing()
	case "ECHO":
		return handleEcho(messages)
	case "SET":
		return handleSet(messages, keys)
	case "GET":
		return handleGet(messages, keys)
	default:
		return []byte{}
	}
}

func handlePing() []byte {
	return EncodeSimpleString("PONG")
}

func handleEcho(messages []string) []byte {
	if len(messages) < 4 {
		return []byte{}
	}
	return EncodeBulkString(strings.TrimSuffix(messages[3], "\r\n"))
}

func handleSet(messages []string, keys map[string]string) []byte {
	if len(messages) < 6 {
		return []byte{}
	}
	key := strings.TrimSpace(messages[3])
	value := strings.TrimSpace(messages[5])
	keys[key] = value
	return EncodeSimpleString("OK")
}

func handleGet(messages []string, keys map[string]string) []byte {
	if len(messages) < 4 {
		return []byte{}
	}
	key := strings.TrimSpace(messages[3])
	if value, ok := keys[key]; ok {
		return EncodeBulkString(value)
	}
	return NullBulkString()

}
