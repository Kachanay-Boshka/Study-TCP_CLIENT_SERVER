package main

import (
	"bufio"
	"log"
	"net"
	"strings"
	"time"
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
		go handler(conn)
	}
}

func handler(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	requestBytes, err := reader.ReadBytes('\n')
	if err != nil {
		log.Println("Ошибка чтения данных: ", err)
		return
	}

	request := strings.TrimSuffix(string(requestBytes), "\n")
	request = strings.TrimSuffix(request, "\r")

	log.Printf("Получен запрос: %s\n", request)

	if request == "time" {
		msg := time.Now().Format("15:04:05")

		conn.Write([]byte(msg + "\n"))

	} else {
		conn.Write([]byte("Неизвестная команда. Используйте 'time'\n"))
	}
}
