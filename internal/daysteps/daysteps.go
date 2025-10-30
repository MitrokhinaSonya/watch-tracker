package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		log.Println("Ошибка: переданы некорректные данные")
		return 0, 0, errors.New("переданы некорректные данные")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		log.Println("Ошибка: некорректные данные")
		return 0, 0, fmt.Errorf("не удалось преобразовать строку: %s. Ошибка: %w", parts[0], err)
	}
	if steps <= 0 {
		log.Println("Ошибка: количество шагов меньше или равна нулю")
		return 0, 0, errors.New("количество шагов меньше или равна нулю")
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		log.Println("Ошибка: некорректная продолжительность")
		return 0, 0, fmt.Errorf("не удалось преобразовать строку: %s. Ошибка: %w", parts[1], err)
	}
	if duration <= 0 {
		log.Println("Ошибка: некорректная продолжительность")
		return 0, 0, errors.New("некорректная продолжительность")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println("Ошибка:", err)
		return ""
	}
	if steps <= 0 {
		return ""
	}

	distanceMeters := float64(steps) * stepLength
	distanceKM := distanceMeters / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println("Ошибка в расчёте калорий:", err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKM, calories)

	return result
}
