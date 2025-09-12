package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert автоматически определяет, является ли ввод кодом Морзе или обычным текстом, и конвертирует его.
// Если введён обычный текст, он конвертируется в код Морзе, и наоборот.
// Возвращает сконвертированную строку и ошибку, если ввод некорректен.
func Convert(input string) (string, error) {
	// Удаляем лишние пробелы и переносы строк
	input = strings.TrimSpace(input)

	if input == "" {
		return "", fmt.Errorf("ERROR: входная строка не может быть пустой")
	}

	if isMorseCode(input) {
		// Конвертируем код Морзе в текст
		text := morse.ToText(input)
		if text == "" && len(input) > 0 {
			return "", fmt.Errorf("ERROR: некорректный код Морзе: %s", input)
		}
		return text, nil
	}

	// Конвертируем текст в код Морзе
	morseCode := morse.ToMorse(input)
	if morseCode == "" && len(input) > 0 {
		return "", fmt.Errorf("ERROR: не удалось конвертировать текст в код Морзе: %s", input)
	}

	return morseCode, nil

}

// isMorseCode проверяет, является ли строка кодом Морзе.
// Проверяет, содержит ли строка только символы кода Морзе (.,- ) и пробелы.
func isMorseCode(s string) bool {
	// Пустая строка не является валидным кодом Морзе
	if s == "" {
		return false
	}

	// Проверяем, содержит ли строка только символы кода Морзе (.,- ) и пробелы
	for _, r := range s {
		if !(r == '.' || r == '-' || r == ' ' || r == '\t' || r == '\n' || r == '\r') {
			// Если находим символ, не входящий в код Морзе- это текст
			return false
		}
	}

	// Если у нас только точки и тире, это, вероятно, код Морзе
	// Но также проверяем, что это не просто одно слово без пробелов
	// https://pkg.go.dev/strings#ContainsAny
	if strings.ContainsAny(s, " ") || strings.ContainsAny(s, "\t\n\r") {
		return true
	}

	// Если это одно слово кода Морзе (без пробелов), оно должно содержать хотя бы одну точку или тире
	return strings.ContainsAny(s, ".-")
}
