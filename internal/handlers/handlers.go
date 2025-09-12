// Пакет handlers
// В этом пакете вы реализуете два хендлера.
// Для корневого эндпоинта / нужно реализовать хендлер, который возвращает HTML из файла index.html.
// Второй хендлер для эндпоинта /upload должен выполнять следующие действия:
// Парсить html-форму из файла index.html.
// Получить файл из формы (не забудьте его закрыть).
// Прочитать данные из файла.
// Передать эти данные в функцию автоопределения из пакета service, которую вы создали, чтобы получить переконвертируемую строку.
// Создать локальный файл.
// Эта операция обычно небезопасна и так делать не рекомендуется,
// но в рамках нашего задания хотелось бы более наглядного результата, поэтому мы решились на этот шаг, ради видимого результата.
// А вообще, обычно используют временные файлы.
// Записать в локальный файл результат конвертации строки.

package handlers

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/types"
)

// отдельная функция для обработки ошибок
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}

}

// Для корневого эндпоинта / нужно реализовать хендлер,// ViewHandler обрабатывает запрос на отображение главной страницы
func ViewHandler(writer http.ResponseWriter, request *http.Request) {
	// Получаем абсолютный путь к файлу index.html
	tmpl := template.Must(template.ParseFiles("files/index.html"))
	err := tmpl.Execute(writer, nil)
	if err != nil {
		http.Error(writer, "Internal server error", http.StatusInternalServerError)
		log.Printf("Error executing template: %v", err)
	}
}

// https://dev.to/coderonfleek/file-uploads-with-htmx-and-golang-57ad
// ensureUploadDir создает директорию для загрузки, если она не существует
func ensureUploadDir(uploadDir string) error {
	// Get the absolute path to the upload directory
	err := os.MkdirAll(uploadDir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create upload directory: %v", err)
	}
	return nil
}

// HandleUpload обрабатывает загрузку файла и конвертирует его содержимое
func HandleUpload(s types.Service, uploadDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		// Парсим форму с файлом
		err := r.ParseMultipartForm(10 << 20) // Максимальный размер файла 10MB
		if err != nil {
			http.Error(w, "Ошибка при разборе формы: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Получаем файл из формы
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Ошибка при получении файла: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()

		// Читаем содержимое файла
		content, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, "Ошибка при чтении файла: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Выводим отладочную информацию
		log.Printf("DEBUG: Получен файл: %s, размер: %d байт\n", header.Filename, len(content))
		log.Printf("DEBUG: Содержимое файла (сырые байты): %v\n", content)
		log.Printf("DEBUG: Содержимое файла (строка): %s\n", string(content))

		// Конвертируем содержимое
		converted, err := s.Convert(string(content))
		if err != nil {
			log.Printf("ERROR: Ошибка при конвертации: %v\n", err)
			http.Error(w, "Ошибка при конвертации: "+err.Error(), http.StatusBadRequest)
			return
		}

		log.Printf("DEBUG: Результат конвертации: %s\n", converted)

		// Создаем директорию для загрузок, если её нет
		if err := ensureUploadDir(uploadDir); err != nil {
			http.Error(w, "Ошибка при создании директории: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Создаем файл для сохранения результата
		outputPath := filepath.Join(uploadDir, "converted_"+header.Filename)
		outputFile, err := os.Create(outputPath)
		if err != nil {
			http.Error(w, "Ошибка при создании файла: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer outputFile.Close()

		// Записываем сконвертированные данные в файл
		_, err = outputFile.WriteString(converted)
		if err != nil {
			http.Error(w, "Ошибка при записи файла: "+err.Error(), http.StatusInternalServerError)
			return
		}

		log.Printf("DEBUG: Файл успешно сохранен: %s\n", outputPath)

		// Отправляем сконвертированные данные обратно клиенту
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(converted))
	}
}
