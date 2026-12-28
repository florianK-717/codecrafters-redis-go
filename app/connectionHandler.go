package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

func handleConnection(conn net.Conn, store *Store, listStore *ListStore) {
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
		response := createResponse(messages, store, listStore)
		conn.Write(response)
	}
}

func createResponse(messages []string, store *Store, listStore *ListStore) []byte {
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
	case "TYPE":
		return handleType(messages, store)
	case "GET":
		return handleGet(messages, store)
	case "RPUSH":
		return handleRPush(messages, listStore)
	case "LRANGE":
		return handleLRange(messages, listStore)
	case "LPUSH":
		return handleLPush(messages, listStore)
	case "LLEN":
		return handleLLen(messages, listStore)
	case "LPOP":
		return handleLPop(messages, listStore)
	case "BLPOP":
		return handleBLPop(messages, listStore)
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
	key := messages[1]
	value := messages[2]
	var expiry time.Time // zero value: never expires

	options := messages[3:]
	for i := 0; i < len(options); i++ {
		switch strings.ToUpper(options[i]) {
		case "PX":
			if i+1 >= len(options) {
				return EncodeError("ERR syntax error")
			}
			ms, err := strconv.Atoi(options[i+1])
			if err != nil || ms <= 0 {
				return EncodeError("ERR invalid expire time in 'set' command")
			}
			expiry = time.Now().Add(time.Duration(ms) * time.Millisecond)
			i++ // skip the milliseconds argument
		default:
			return EncodeError("ERR syntax error")
		}
	}

	store.Set(key, value, expiry, StringValue)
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

func handleType(messages []string, store *Store) []byte {
	if len(messages) != 2 {
		return []byte{}
	}
	value := store.GetType(messages[1])
	return EncodeSimpleString(string(value))
}

func handleLPush(messages []string, listStore *ListStore) []byte {
	if len(messages) < 3 {
		return []byte{}
	}
	listLength := listStore.LPush(messages[1], messages[2:]...)
	return EncodeInteger(listLength)
}

func handleRPush(messages []string, listStore *ListStore) []byte {
	if len(messages) < 3 {
		return []byte{}
	}
	listLength := listStore.RPush(messages[1], messages[2:]...)
	return EncodeInteger(listLength)
}

func handleLRange(messages []string, listStore *ListStore) []byte {
	if len(messages) < 4 {
		return []byte{}
	}

	start, err := strconv.Atoi(messages[2])
	if err != nil {
		return []byte{}
	}
	stop, err := strconv.Atoi(messages[3])
	if err != nil {
		return []byte{}
	}

	return EncodeArray(listStore.LRange(messages[1], start, stop))
}

func handleLLen(messages []string, listStore *ListStore) []byte {
	if len(messages) != 2 {
		return []byte{}
	}
	return EncodeInteger(listStore.LLen(messages[1]))
}

func handleLPop(messages []string, listStore *ListStore) []byte {
	if len(messages) < 2 || len(messages) > 3 {
		return []byte{}
	}

	if len(messages) == 3 {
		count, err := strconv.Atoi(messages[2])
		if err != nil || count < 0 {
			return []byte{}
		}
		removedEntry, ok := listStore.LPop(messages[1], count)
		if !ok {
			return NullBulkString()
		}
		return EncodeArray(removedEntry)
	}

	removedEntry, ok := listStore.LPop(messages[1], 1)
	if !ok {
		return NullBulkString()
	}
	return EncodeBulkString(removedEntry[0])

}

func handleBLPop(messages []string, listStore *ListStore) []byte {
	if len(messages) != 3 {
		return []byte{}
	}
	seconds, err := strconv.ParseFloat(messages[2], 64)
	if err != nil || seconds < 0 {
		return []byte{}
	}

	timeout := time.Duration(seconds * float64(time.Second))
	removedEntry, ok := listStore.BLPop(messages[1], timeout)

	if !ok {
		return NullArray()
	}
	return EncodeArray([]string{messages[1], removedEntry})
}
