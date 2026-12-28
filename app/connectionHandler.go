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
	case "TYPE":
		return handleType(messages, store)
	case "GET":
		return handleGet(messages, store)
	case "RPUSH":
		return handleRPush(messages, store)
	case "LRANGE":
		return handleLRange(messages, store)
	case "LPUSH":
		return handleLPush(messages, store)
	case "LLEN":
		return handleLLen(messages, store)
	case "LPOP":
		return handleLPop(messages, store)
	case "BLPOP":
		return handleBLPop(messages, store)
	case "XADD":
		return handleXadd(messages, store)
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
	value, ok, err := store.Get(messages[1])
	if err != nil {
		return EncodeError(err.Error())
	}
	if !ok {
		return NullBulkString()
	}
	return EncodeBulkString(value)
}

func handleType(messages []string, store *Store) []byte {
	if len(messages) != 2 {
		return []byte{}
	}
	value := store.GetType(messages[1])
	return EncodeSimpleString(string(value))
}

func handleLPush(messages []string, store *Store) []byte {
	if len(messages) < 3 {
		return []byte{}
	}
	listLength, err := store.LPush(messages[1], messages[2:]...)
	if err != nil {
		return EncodeError(err.Error())
	}
	return EncodeInteger(listLength)
}

func handleRPush(messages []string, store *Store) []byte {
	if len(messages) < 3 {
		return []byte{}
	}
	listLength, err := store.RPush(messages[1], messages[2:]...)
	if err != nil {
		return EncodeError(err.Error())
	}
	return EncodeInteger(listLength)
}

func handleLRange(messages []string, store *Store) []byte {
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

	list, err := store.LRange(messages[1], start, stop)
	if err != nil {
		return EncodeError(err.Error())
	}
	return EncodeArray(list)
}

func handleLLen(messages []string, store *Store) []byte {
	if len(messages) != 2 {
		return []byte{}
	}
	length, err := store.LLen(messages[1])
	if err != nil {
		return EncodeError(err.Error())
	}
	return EncodeInteger(length)
}

func handleLPop(messages []string, store *Store) []byte {
	if len(messages) < 2 || len(messages) > 3 {
		return []byte{}
	}

	if len(messages) == 3 {
		count, err := strconv.Atoi(messages[2])
		if err != nil || count < 0 {
			return []byte{}
		}
		removedEntry, ok, err := store.LPop(messages[1], count)
		if err != nil {
			return EncodeError(err.Error())
		}
		if !ok {
			return NullBulkString()
		}
		return EncodeArray(removedEntry)
	}

	removedEntry, ok, err := store.LPop(messages[1], 1)
	if err != nil {
		return EncodeError(err.Error())
	}
	if !ok {
		return NullBulkString()
	}
	return EncodeBulkString(removedEntry[0])

}

func handleBLPop(messages []string, store *Store) []byte {
	if len(messages) != 3 {
		return []byte{}
	}
	seconds, err := strconv.ParseFloat(messages[2], 64)
	if err != nil || seconds < 0 {
		return []byte{}
	}

	timeout := time.Duration(seconds * float64(time.Second))
	removedEntry, ok, err := store.BLPop(messages[1], timeout)
	if err != nil {
		return EncodeError(err.Error())
	}
	if !ok {
		return NullArray()
	}
	return EncodeArray([]string{messages[1], removedEntry})
}

func handleXadd(messages []string, store *Store) []byte {

	if len(messages) < 3 {
		return []byte{}
	}

	streamKey := messages[1]
	streamEntry := map[string]string{}
	entryId := messages[2]
	streamEntry["id"] = entryId

	for i := 3; i < len(messages); i = i + 2 {
		key := messages[i]
		value := ""
		if i+1 < len(messages) {
			value = messages[i+1]
		}
		streamEntry[key] = value
	}

	err := store.StreamAdd(streamKey, streamEntry)

	if err != nil {
		return EncodeError(err.Error())
	}

	return EncodeBulkString(entryId)

}
