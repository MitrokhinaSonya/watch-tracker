package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		log.Println("Ошибка: переданы некорректные данные")
		return 0, "", 0, errors.New("переданы некорректные данные")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		log.Println("Ошибка: некорректные данные")
		return 0, "", 0, fmt.Errorf("не удалось преобразовать строку: %s. Ошибка: %w", parts[0], err)
	}

	if steps <= 0 {
		log.Println("Ошибка: количество шагов меньше или равно нулю")
		return 0, "", 0, errors.New("количество шагов меньше или равна нулю")
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		log.Println("Ошибка: некорректные данные")
		return 0, "", 0, fmt.Errorf("не удалось преобразовать строку: %s. Ошибка: %w", parts[2], err)
	}

	if duration <= 0 {
		log.Println("Ошибка: продолжительность меньше или равна нулю")
		return 0, "", 0, errors.New("продолжительность меньше или равна нулю")
	}

	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {
	strideLength := height * stepLengthCoefficient
	distance := float64(steps) * strideLength / mInKm

	return distance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)
	meanSpeed := dist / duration.Hours()

	return meanSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	var dist, mSpeed, cal float64
	var calErr error

	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	switch activity {
	case "Бег":
		dist = distance(steps, height)
		mSpeed = meanSpeed(steps, height, duration)
		cal, calErr = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		dist = distance(steps, height)
		mSpeed = meanSpeed(steps, height, duration)
		cal, calErr = WalkingSpentCalories(steps, weight, height, duration)
	default:
		log.Println("Ошибка: переданы некорректные данные")
		return "", errors.New("неизвестный тип тренировки")
	}

	if calErr != nil {
		log.Println(calErr)
		return "", calErr
	}

	durationHours := duration.Hours()
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, durationHours, dist, mSpeed, cal)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		log.Println("Ошибка: переданы некорректные данные")
		return 0, errors.New("переданы некорректные данные")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		log.Println("Ошибка: переданы некорректные данные")
		return 0, errors.New("переданы некорректные данные")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := ((weight * meanSpeed * durationInMinutes) / minInH) * walkingCaloriesCoefficient

	return calories, nil
}
