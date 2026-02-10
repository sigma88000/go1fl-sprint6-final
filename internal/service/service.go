package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

type Service struct{}

// New создаёт сервис конвертации.
func New() *Service { return &Service{} }

// ConvertAuto определяет формат входа и конвертирует:
// - если похоже на морзе -> в текст
// - иначе -> в морзе
func (s *Service) ConvertAuto(input string) (string, error) {
	in := strings.TrimSpace(input)
	if in == "" {
		return "", errors.New("empty input")
	}

	if looksLikeMorse(in) {
		// Нормализуем пробелы: в морзе слова часто разделяют 3 пробелами.
		in = normalizeSpaces(in)
		out := morse.ToText(in)
		out = strings.TrimSpace(out)
		if out == "" {
			return "", errors.New("failed to decode morse (empty result)")
		}
		return out, nil
	}

	// Текст -> морзе
	out := morse.ToMorse(in)
	out = strings.TrimSpace(out)
	if out == "" {
		return "", errors.New("failed to encode text (empty result)")
	}
	return out, nil
}

func looksLikeMorse(s string) bool {
	// Разрешаем только: '.', '-', пробелы и перевод строки/таб.
	for _, r := range s {
		switch r {
		case '.', '-', ' ', '\n', '\r', '\t':
			// ok
		default:
			return false
		}
	}
	// Если вообще нет точек/тире — это не морзе.
	return strings.ContainsAny(s, ".-")
}

func normalizeSpaces(s string) string {
	// приводим любые whitespace к обычным пробелам и схлопываем последовательности
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}
