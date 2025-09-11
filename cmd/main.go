package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// debug
	// morseText := ".--. .-. .. .-- . -"
	// text := "Привет"
	// fmt.Println(service.Convert(morseText))
	// fmt.Println(service.Convert(text))

	// тестовый сервер (старая версия)
	// http.HandleFunc("/", handlers.ViewHandler)
	// http.HandleFunc("/upload", handlers.HandleUpload)
	// fmt.Println("Сервер запускается на порту 8080...")
	// err := http.ListenAndServe("localhost:8080", nil)
	// log.Fatal(err)

	// server := server.NewServer(log.New(os.Stdout, "", log.LstdFlags))
	// server.HTTPServer.ListenAndServe()

	// Создаем стандартный логгер
	logger := log.New(log.Writer(), "Сервер: ", log.LstdFlags)

	// Создаем сервер
	server := server.NewServer(logger)

	// Выводим сообщение о запуске сервера
	logger.Println("Сервер запущен по адресу http://localhost:8080")

	// Запускаем сервер. Это заблокирует выполнение до остановки сервера
	err := server.HTTPServer.ListenAndServe()
	if err != nil {
		logger.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
