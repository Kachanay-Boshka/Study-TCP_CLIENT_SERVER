package timehandler

import (
	"bufio"
	"log"
	"net"
	"strings"
	"time"
)

func HandleTime(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	requestByt, err := reader.ReadBytes('\n')
	if err != nil {
		log.Println("Ошибка чтения данных от клиента: ", err)
		return
	}
	request := strings.TrimSuffix(string(requestByt), "\n")
	request = strings.TrimSuffix(request, "\r")

	log.Printf("Получен запрос: %s\n", request)

	if request == "time" {
		msg := time.Now().Format("15:04:05")

		conn.Write([]byte(msg + "\n"))

	} else {
		conn.Write([]byte("Неизвестная команда. Используйте 'time'\n"))
	}

}
