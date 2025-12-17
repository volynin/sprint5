package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем входные параметры на корректность
	if steps <= 0 {
		return 0, fmt.Errorf("the number of steps must be greater than zero")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("the weight must be greater than zero")
	}
	if height <= 0 {
		return 0, fmt.Errorf("the height should be more than zero")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("the duration must be greater than zero")
	}

	// Рассчитываем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Рассчитываем количество калорий
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	// Применяем корректирующий коэффициент
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем входные параметры на корректность
	if steps <= 0 {
		return 0, fmt.Errorf("the number of steps must be greater than zero")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("the weight must be greater than zero")
	}
	if height <= 0 {
		return 0, fmt.Errorf("the height should be more than zero")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("the duration must be greater than zero")
	}

	// Рассчитываем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Рассчитываем количество калорий
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверяем, что продолжительность больше 0
	if duration <= 0 {
		return 0
	}

	// Вычисляем дистанцию в километрах
	dist := Distance(steps, height)

	// Переводим продолжительность в часы
	durationHours := duration.Hours()

	// Вычисляем среднюю скорость
	meanSpeed := dist / durationHours

	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	// Рассчитываем длину шага
	stepLength := height * stepLengthCoefficient

	// Умножаем количество шагов на длину шага
	totalDistanceMeters := float64(steps) * stepLength

	// Переводим дистанцию в километры
	distanceKilometers := totalDistanceMeters / mInKm

	return distanceKilometers
}
