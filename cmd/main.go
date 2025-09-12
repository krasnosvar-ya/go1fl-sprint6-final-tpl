package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// ServiceWrapper обертка для сервиса, чтобы удовлетворить интерфейсу types.Service
type ServiceWrapper struct{}

// Convert вызывает функцию конвертации из пакета service
func (sw *ServiceWrapper) Convert(input string) (string, error) {
	return service.Convert(input)
}

func main() {
	// Создаем стандартный логгер
	logger := log.New(os.Stdout, "Сервер: ", log.LstdFlags)

	// Создаем экземпляр сервиса
	serviceWrapper := &ServiceWrapper{}

	// Получаем абсолютный путь к директории для загрузок
	execPath, err := os.Executable()
	if err != nil {
		logger.Fatalf("Не удалось получить путь к исполняемому файлу: %v", err)
	}
	uploadDir := filepath.Join(filepath.Dir(execPath), "uploads")

	// Создаем директорию для загрузок, если она не существует
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		logger.Fatalf("Не удалось создать директорию для загрузок: %v", err)
	}

	// Создаем сервер
	srv := server.NewServer(logger, serviceWrapper, uploadDir)

	// Выводим сообщение о запуске сервера
	logger.Println("Сервер запущен по адресу http://localhost:8080")

	// Запускаем сервер. Это заблокирует выполнение до остановки сервера
	if err := srv.HTTPServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
