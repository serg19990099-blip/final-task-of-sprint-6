package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Translator - функция, которая распознает код, азбука морзе или обычный текст
func Translator(inputCode string) (string, error) {

	// убираем все пробелы между символами
	inputCode = strings.TrimSpace(inputCode)

	// проеряем на момент того, что код будет пустым
	if inputCode == "" {
		return "", errors.New("empty input")
	}

	// перевод в морзе если есть точка или тире
	if strings.ContainsAny(inputCode, ".-") {
		return morse.ToText(inputCode), nil
	}

	// иначе обычный текст
	return morse.ToMorse(inputCode), nil
}
