package main

import (
	"log"
	"net"
	"study/tcp_client_server/internal/timehandler"
)

var proto = "tcp4"
var addr = "0.0.0.0:12345"

func main() {
	listener, err := net.Listen(proto, addr)
	if err != nil {
		log.Fatal("Ошибка запуска сервера: ", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Ошибка соединения с клиентом: ", err)
			continue
		}
		go timehandler.HandleTime(conn)
	}
}
