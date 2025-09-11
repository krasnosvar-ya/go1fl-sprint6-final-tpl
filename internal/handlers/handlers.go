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
// Для генерации имени файла вы можете использовать время с помощью time.Now().UTC().String().
// Чтобы получить расширения файла, используйте filepath.Ext().
// Вернуть результат конвертации строки.
// Там, где это необходимо, обработайте возможные ошибки. Статус при возникновении ошибок http.StatusInternalServerError.

package handlers

import (
	"bufio"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// отдельная функция для обработки ошибок
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}

}

// Для корневого эндпоинта / нужно реализовать хендлер, который возвращает HTML из файла index.html.
func ViewHandler(writer http.ResponseWriter, request *http.Request) {
	html, err := template.ParseFiles("../files/index.html")
	check(err)
	err = html.Execute(writer, nil)
	check(err)
}

// https://dev.to/coderonfleek/file-uploads-with-htmx-and-golang-57ad
// ensureUploadDir создает директорию для загрузки, если она не существует
func ensureUploadDir() (string, error) {
	uploadDir := "./files/tempFiles"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}
	return uploadDir, nil
}

// handleUpload обрабатывает загружаемый файл
func HandleUpload(w http.ResponseWriter, r *http.Request) {
	// Устанавливаем максимальный размер загружаемого файла (10 МБ)
	const maxUploadSize = 10 << 20 // 10 МБ
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	// Разбираем данные multipart-формы
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "Файл слишком большой. Пожалуйста, выберите файл размером не более 10 МБ", http.StatusBadRequest)
		log.Printf("Ошибка разбора multipart-формы: %v", err)
		return
	}

	// Получаем загруженный файл из формы
	// После получения файла из формы

	file, handler, err := r.FormFile("myFile") // "myFile" is the name attribute of the input type="file"
	if err != nil {
		http.Error(w, "Ошибка получения файла", http.StatusBadRequest)
		log.Printf("Ошибка получения файла из формы: %v", err)
		return
	}
	defer file.Close()
	// Создаем сканер для построчного чтения файла
	scanner := bufio.NewScanner(file)
	var strFile string // строка для хранения содержимого файла
	if scanner.Scan() {
		firstLine := scanner.Text()
		strFile = firstLine
		// Теперь можно использовать firstLine
		fmt.Println("Первая строка:", firstLine)
	}

	if err := scanner.Err(); err != nil {
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	// You can now process the file, for example, print its details and content.
	fmt.Fprintf(w, "File Name: %s\n", handler.Filename)
	fmt.Fprintf(w, "File Size: %d bytes\n", handler.Size)
	fmt.Fprintf(w, "MIME Header: %s\n", handler.Header.Get("Content-Type"))

	fmt.Fprintf(w, "File Content: %s\n", strFile)
	// сохраняем строку в новый файл
	// Define the file path and the string to write
	strFileAfterConvert, err := service.Convert(strFile)
	if err != nil {
		http.Error(w, "Ошибка конвертации файла", http.StatusInternalServerError)
		return
	}
	// Ensure upload directory exists
	uploadDir, err := ensureUploadDir()
	if err != nil {
		http.Error(w, "Ошибка сервера: не удалось создать директорию для загрузки", http.StatusInternalServerError)
		log.Printf("Ошибка создания директории для загрузки: %v", err)
		return
	}

	timeString := time.Now().UTC().Format("2006-01-02-15-04-05")
	filePath := filepath.Join(uploadDir, timeString+filepath.Ext(handler.Filename))
	content := strFileAfterConvert

	// Для генерации имени файла используем текущее время
	// filepath.Ext() используется для получения расширения файла
	// Права доступа 0644: чтение и запись для владельца, только чтение для остальных
	f, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Ошибка сервера: не удалось создать файл", http.StatusInternalServerError)
		log.Printf("Ошибка создания файла %s: %v", filePath, err)
		return
	}

	// Записываем строку в файл
	if _, err = f.WriteString(content); err != nil {
		f.Close()
		http.Error(w, "Ошибка сервера: не удалось записать в файл", http.StatusInternalServerError)
		log.Printf("Ошибка записи в файл %s: %v", filePath, err)
		return
	}

	if err := f.Close(); err != nil {
		http.Error(w, "Ошибка сервера: не удалось закрыть файл", http.StatusInternalServerError)
		log.Printf("Ошибка закрытия файла %s: %v", filePath, err)
		return
	}

	log.Printf("Файл успешно сохранен в %s", filePath)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Файл успешно обработан и сохранен как: %s\n", filePath)
	fmt.Fprintf(w, "Содержимое файла: %s\n", strFileAfterConvert)
}
