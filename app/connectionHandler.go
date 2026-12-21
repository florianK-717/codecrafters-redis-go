package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
)

func handleConnection(conn net.Conn, store *Store) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		messages, err := ParseMessage(reader)
		if err != nil {
			if err != io.EOF {
				fmt.Println("Error reading message: ", err.Error())
			}
			return
		}
		fmt.Printf("Command received: %q\n", messages)
		response := createResponse(messages, store)
		conn.Write(response)
	}
}

func createResponse(messages []string, store *Store) []byte {
	if len(messages) < 1 {
		return []byte{}
	}
	command := strings.ToUpper(messages[0])

	switch command {
	case "PING":
		return handlePing()
	case "ECHO":
		return handleEcho(messages)
	case "SET":
		return handleSet(messages, store)
	case "GET":
		return handleGet(messages, store)
	default:
		return []byte{}
	}
}

func handlePing() []byte {
	return EncodeSimpleString("PONG")
}

func handleEcho(messages []string) []byte {
	if len(messages) < 2 {
		return []byte{}
	}
	return EncodeBulkString(messages[1])
}

func handleSet(messages []string, store *Store) []byte {
	if len(messages) < 3 {
		return []byte{}
	}
	store.Set(messages[1], messages[2])
	return EncodeSimpleString("OK")
}

func handleGet(messages []string, store *Store) []byte {
	if len(messages) < 2 {
		return []byte{}
	}
	if value, ok := store.Get(messages[1]); ok {
		return EncodeBulkString(value)
	}
	return NullBulkString()
}
