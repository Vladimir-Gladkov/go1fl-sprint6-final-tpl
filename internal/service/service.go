package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoMorse(data string) (string, error) {
	// Проверяем пустую строку
	if data == "" {
		return "", errors.New("data is empty")
	}
	// Очистка строки
	cleaned := strings.ReplaceAll(data, "-", "")
	cleaned = strings.ReplaceAll(cleaned, ".", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	// Обнаружили обычный текст, переводим его в Морзе.
	if cleaned != "" {
		return morse.ToMorse(strings.ToLower(data)), nil
	}
	// Обнаружили символы Морзе, переводим их в текст
	return morse.ToText(strings.ToLower(data)), nil
}
