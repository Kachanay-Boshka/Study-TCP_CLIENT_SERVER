# Time Server — TCP сервер времени на Go

Простое сетевое приложение, демонстрирующее основы TCP-сокетов в Go. Сервер обрабатывает текстовые команды и возвращает текущее время.

## Возможности

- TCP-сервер с поддержкой нескольких клиентов (горутины)
- Текстовый протокол (команда `time`)
- Форматирование времени (часы:минуты:секунды)


## Быстрый старт
### Запуск сервера
```bash
go run server.go
```

### Запуск клиента 
- Через файл client.go
```bash
go run client.go
```

- Через telnet
```bash
telnet localhost 12345
```

###Ожидаемый результат
- При отвправке сообщения `time`
```bash
Trying 127.0.0.1...
Connected to localhost.
Escape character is '^]'.
time
01:53:03
Connection closed by foreign host.
```
- При отправке другого сообщения
```bash
Trying 127.0.0.1...
Connected to localhost.
Escape character is '^]'.
er
Неизвестная команда. Используйте 'time'
Connection closed by foreign host.
``` 