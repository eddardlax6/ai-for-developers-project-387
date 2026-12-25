package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/eddardlax6/ai-for-developers-project-387/internal/calendar"
	"github.com/eddardlax6/ai-for-developers-project-387/internal/static"
)

func main() {
	addr, err := listenAddr()
	if err != nil {
		log.Fatal(err)
	}
	handler, err := newHandler(os.Getenv("STATIC_DIR"))
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("календарь слушает %s", addr)
	log.Fatal(server.ListenAndServe())
}

/*
newHandler собирает обработчик запросов. Без staticDir (dev-стек) сервер —
только API, фронтенд раздаёт Vite. С staticDir (production-образ) сервер сам
отдаёт собранный фронтенд из каталога, а /api/… по-прежнему отвечает API.
*/
func newHandler(staticDir string) (http.Handler, error) {
	api := calendar.NewHandler(calendar.NewStore(), time.Now)
	if staticDir == "" {
		return api, nil
	}
	return static.New(staticDir, api)
}

/*
listenAddr возвращает адрес, на котором сервер принимает запросы.

PORT задаёт хостинг (например, Render): тогда сервер слушает этот порт на всех
интерфейсах, а LISTEN_ADDR игнорируется. Без PORT адрес берётся из LISTEN_ADDR,
а без него — локальный 127.0.0.1:8080, как в dev-стеке.
*/
func listenAddr() (string, error) {
	port := os.Getenv("PORT")
	if port == "" {
		if addr := os.Getenv("LISTEN_ADDR"); addr != "" {
			return addr, nil
		}
		return "127.0.0.1:8080", nil
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return "", fmt.Errorf("PORT=%q: ожидается номер порта от 1 до 65535", port)
	}
	return ":" + strconv.FormatUint(number, 10), nil
}
