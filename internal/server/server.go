// Создайте структуру сервера с полями для логгера (log.Logger) и http-сервера (http.Server).
// Создайте функцию, в которой нужно создать http-роутер. Функция принимает log.Logger и возвращает экземпляр структуры вашего сервера.
// Зарегистрируйте ваши хендлеры в http-роутере.
// Создайте экземпляр структуры http.Server. Для настройки вашего сервера используйте следующие поля:
// Addr — используйте порт 8080.
// Handler — передайте ваш http-роутер.
// ErrorLog — передайте ваш логгер.
// ReadTimeout — таймаут для чтения. 5 секунд.
// WriteTimeout — таймаут для записи. 10 секунд.
// IdleTimeout — таймаут ожидания следующего запроса. 15 секунд.
// Верните ссылку на ваш сервер.

package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/types"
)

// Структура сервера с полями для логгера, http-сервера и сервиса.
type Server struct {
	Logger     *log.Logger
	Service    types.Service
	UploadDir  string
	HTTPServer *http.Server
}

// Функция для создания HTTP-роутера и возврата экземпляра сервера.
func NewServer(logger *log.Logger, service types.Service, uploadDir string) *Server {
	// Создаем новый роутер (мультиплексор)
	router := http.NewServeMux()

	// Регистрируем хендлеры в роутере.
	router.HandleFunc("/", handlers.ViewHandler)
	router.HandleFunc("/upload", handlers.HandleUpload(service, uploadDir))

	// Создаем экземпляр http.Server с настройками
	httpServer := &http.Server{
		Addr:         ":8080", // Используем порт 8080
		Handler:      router,  // Передаем роутер
		ErrorLog:     logger,  // Передаем логгер
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Возвращаем экземпляр структуры сервера
	return &Server{
		Logger:     logger,
		Service:    service,
		UploadDir:  uploadDir,
		HTTPServer: httpServer,
	}
}
