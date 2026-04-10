package timehandler

import (
	"bufio"
	"net"
	"strings"
	"sync"
	"testing"
)

func TestHandleTime(t *testing.T) {

	tests := []struct {
		name      string
		input     string
		errMsg    string
		checkTime bool
	}{
		{
			name:      "Тест 1: правильный запрос 'time'",
			input:     "time\n",
			checkTime: true,
		},
		{
			name:      "Тест 2: неправильный запрос",
			input:     "delte\n",
			checkTime: false,
			errMsg:    "Неизвестная команда. Используйте 'time'",
		},
		{
			name:      "Тест 3: Пустой запрос",
			input:     "\n",
			checkTime: false,
			errMsg:    "Неизвестная команда. Используйте 'time'",
		},
		{
			name:      "Тест 4: Запрос с пробелами",
			input:     "  time   \n",
			checkTime: false,
			errMsg:    "Неизвестная команда. Используйте 'time'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			srv, cl := net.Pipe()
			defer srv.Close()
			defer cl.Close()

			var wg sync.WaitGroup
			wg.Add(1)

			go func() {
				defer wg.Done()
				HandleTime(srv)
			}()

			_, err := cl.Write([]byte(tt.input))
			if err != nil {
				t.Fatalf("Ошибка отправки: %v", err)
			}

			reader := bufio.NewReader(cl)
			response, err := reader.ReadBytes('\n')
			if err != nil {
				t.Fatalf("Ошибка чтения: %v", err)
			}

			gotMsg := strings.TrimSuffix(string(response), "\n")
			gotMsg = strings.TrimSuffix(gotMsg, "\r")

			if tt.checkTime {
				// Проверка формата времени HH:MM:SS
				if len(gotMsg) != 8 {
					t.Errorf("Неверный формат времени. Получено: %s", gotMsg)
				}
				for i, ch := range gotMsg {
					if i == 2 || i == 5 {
						if ch != ':' {
							t.Errorf("Ожидалось ':' на позиции %d, получили %c", i, ch)
						}
					} else {
						if ch < '0' || ch > '9' {
							t.Errorf("Ожидалась цифра на позиции %d, получили %c", i, ch)
						}
					}
				}
			} else {
				if gotMsg != tt.errMsg {
					t.Errorf("Ожидалось: %s\nПолучили: %s", tt.errMsg, gotMsg)
				}
			}

			wg.Wait()
		})
	}
}
