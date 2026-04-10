package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

var proto = "tcp4"
var addr = "localhost:12345"

func main() {
	conn, err := net.Dial(proto, addr)
	if err != nil {
		log.Fatal("Не удалось выполнить соединение с сервером: ", err)
	}
	defer conn.Close()

	_, err = conn.Write([]byte("time\n"))
	if err != nil {
		log.Fatal("Не удалось передать данные по сети (клиент): ", err)
	}

	reader := bufio.NewReader(conn)
	msg, err := reader.ReadBytes('\n')
	if err != nil {
		log.Fatal("Не удалось прочитать ответ от сервера (клиент): ", err)
	}

	fmt.Print("Ответ от сервера: ", string(msg))
}
