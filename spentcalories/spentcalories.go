package spentcalories

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	stepLengthCoefficient      = 0.45
	mInKm                      = 1000.0
	minInH                     = 60.0
	walkingCaloriesCoefficient = 0.5
)

// parseTraining разбирает строку с данными тренировки
func parseTraining(data string) (int, string, time.Duration, error) {
	// Разделяем строку по запятой
	parts := strings.Split(data, ",")

	// Проверяем, что длина слайса равна 3
	if len(parts) != 3 {
		return 0, "", 0, errors.New("неверный формат данных: ожидается 'шаги,тип,продолжительность'")
	}

	// Преобразуем количество шагов в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка преобразования шагов: %w", err)
	}

	// Преобразуем продолжительность в time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга продолжительности: %w", err)
	}

	return steps, parts[1], duration, nil
}

// distance вычисляет дистанцию в километрах
func distance(steps int, height float64) float64 {
	// Вычисляем длину шага
	stepLength := height * stepLengthCoefficient

	// Вычисляем дистанцию в метрах и переводим в километры
	return float64(steps) * stepLength / mInKm
}

// meanSpeed вычисляет среднюю скорость в км/ч
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверяем, что продолжительность больше 0
	if duration <= 0 {
		return 0
	}

	// Вычисляем дистанцию
	dist := distance(steps, height)

	// Переводим продолжительность в часы
	durationHours := duration.Hours()

	// Вычисляем среднюю скорость
	return dist / durationHours
}

// RunningSpentCalories вычисляет калории при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем входные параметры
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	// Вычисляем среднюю скорость
	avgSpeed := meanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Вычисляем калории
	calories := (weight * avgSpeed * durationMinutes) / minInH

	return calories, nil
}

// WalkingSpentCalories вычисляет калории при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем входные параметры
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	// Вычисляем среднюю скорость
	avgSpeed := meanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Вычисляем калории с корректирующим коэффициентом
	calories := (weight * avgSpeed * durationMinutes) / minInH
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

// TrainingInfo возвращает информацию о тренировке
func TrainingInfo(data string, weight, height float64) (string, error) {
	// Получаем данные из строки
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}

	// Вычисляем дистанцию
	dist := distance(steps, height)

	// Вычисляем среднюю скорость
	avgSpeed := meanSpeed(steps, height, duration)

	// Переводим продолжительность в часы
	durationHours := duration.Hours()

	// В зависимости от типа тренировки вычисляем калории
	var calories float64
	var trainingTypeRu string

	switch trainingType {
	case "Бег":
		trainingTypeRu = "Бег"
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		trainingTypeRu = "Ходьба"
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	// Формируем строку результата
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f",
		trainingTypeRu, durationHours, dist, avgSpeed, calories), nil
}
