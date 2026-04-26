package main

import (
	"net"
)

func Pong(conn net.Conn) {
	conn.Write([]byte("+PONG\r\n"))
}
