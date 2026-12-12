package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoMorse(data string) (string, error) {
	// Проверяем пустую строку
	if strings.TrimSpace(data) == "" {
		return "", errors.New("data is empty")
	}
	// Очистка строки
	cleaned := strings.Map(func(r rune) rune {
		if r == '.' || r == '-' || unicode.IsSpace(r) {
			return -1 // -1 = «выкинуть этот символ»
		}
		return r
	}, data)

	// Обнаружили обычный текст, переводим его в Морзе.
	if cleaned != "" {
		return morse.ToMorse(data), nil
	}
	// Обнаружили символы Морзе, переводим их в текст
	morseData := strings.TrimSpace(data)
	return morse.ToText(morseData), nil
}
