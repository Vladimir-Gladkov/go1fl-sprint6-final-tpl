package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoMorse(data string) (string, error) {
	// Проверяем пустую строку
	if strings.TrimSpace(data) == "" {
		return "", errors.New("data is empty")
	}
	// Очистка строки
	cleaned := strings.NewReplacer(
		".", "", "-", "",
		" ", "", "\n", "", "\r", "", "\t", "",
	).Replace(data)

	// Обнаружили обычный текст, переводим его в Морзе.
	if cleaned != "" {
		return morse.ToMorse(data), nil
	}
	// Обнаружили символы Морзе, переводим их в текст
	return morse.ToText(data), nil
}
