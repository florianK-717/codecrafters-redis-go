package main

import (
	"net"
)

func SendPong(conn net.Conn) {
	conn.Write([]byte("+PONG\r\n"))
}
