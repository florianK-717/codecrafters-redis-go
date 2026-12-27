package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ParseMessage reads one command from the reader and returns only its
// arguments, without RESP type and length lines.
// Example: "*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n" -> ["ECHO", "hey"]
func ParseMessage(reader *bufio.Reader) ([]string, error) {
	line, err := readLine(reader)
	if err != nil {
		return nil, err
	}

	// Inline command, e.g. "PING\r\n" sent via telnet
	if !strings.HasPrefix(line, "*") {
		return strings.Fields(line), nil
	}

	count, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, fmt.Errorf("invalid array length %q", line)
	}

	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		arg, err := readBulkString(reader)
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}
	return args, nil
}

// readBulkString reads "$<len>\r\n<data>\r\n" and returns <data>.
func readBulkString(reader *bufio.Reader) (string, error) {
	line, err := readLine(reader)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(line, "$") {
		return "", fmt.Errorf("expected bulk string, got %q", line)
	}
	length, err := strconv.Atoi(line[1:])
	if err != nil || length < 0 {
		return "", fmt.Errorf("invalid bulk string length %q", line)
	}

	// Read exactly length bytes plus the trailing \r\n, so values may
	// themselves contain \r\n.
	data := make([]byte, length+2)
	if _, err := io.ReadFull(reader, data); err != nil {
		return "", err
	}
	return string(data[:length]), nil
}

// readLine reads up to \n and strips the trailing \r\n.
func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// EncodeSimpleString encodes s as a RESP simple string: +<s>\r\n
func EncodeSimpleString(s string) []byte {
	return []byte("+" + s + "\r\n")
}

// EncodeBulkString encodes s as a RESP bulk string: $<len>\r\n<s>\r\n
func EncodeBulkString(s string) []byte {
	var buffer bytes.Buffer
	buffer.WriteString("$")
	buffer.WriteString(strconv.Itoa(len(s)))
	buffer.WriteString("\r\n")
	buffer.WriteString(s)
	buffer.WriteString("\r\n")
	return buffer.Bytes()
}

func EncodeArray(messages []string) []byte {
	var buffer bytes.Buffer
	buffer.WriteString("*")
	buffer.WriteString(strconv.Itoa(len(messages)))
	buffer.WriteString("\r\n")
	for _, message := range messages {
		buffer.WriteString(string(EncodeBulkString(message)))
	}
	return buffer.Bytes()
}

func EncodeEmptyArray() []byte {
	return []byte("*0\r\n")
}

func NullArray() []byte {
	return []byte("*-1\r\n")
}

func EncodeInteger(i int) []byte {
	var buffer bytes.Buffer
	buffer.WriteString(":")
	if i < 0 {
		buffer.WriteString("-")
	}
	buffer.WriteString(strconv.Itoa(i))
	buffer.WriteString("\r\n")
	return buffer.Bytes()
}

func NullBulkString() []byte {
	return []byte("$-1\r\n")
}

// EncodeError encodes msg as a RESP simple error: -<msg>\r\n
func EncodeError(msg string) []byte {
	return []byte("-" + msg + "\r\n")
}
