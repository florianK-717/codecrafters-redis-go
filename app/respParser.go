package main

import (
	"bytes"
	"strconv"
)

func ParseMessage(msg string) []string {
	return nil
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

func NullBulkString() []byte {
	return []byte("$-1\r\n")
}
