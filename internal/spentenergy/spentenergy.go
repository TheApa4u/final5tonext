package spentenergy

import (
	"errors"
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
	if steps == 0 {
		return 0, errors.New("количество шагов не может быть нулевым")
	}
	if steps < 0 {
		return 0, errors.New("количество шагов не может быть отрицательным")
	}
	if weight <= 0 {
		return 0, errors.New("вес не может быть нулевым или отрицательным")
	}
	if height <= 0 {
		return 0, errors.New("рост не может быть нулевым или отрицательным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность не может быть нулевой или отрицательной")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	if meanSpeed == 0 {
		return 0, errors.New("невозможно рассчитать среднюю скорость")
	}

	durationMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationMinutes) / minInH
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps == 0 {
		return 0, errors.New("количество шагов не может быть нулевым")
	}
	if steps < 0 {
		return 0, errors.New("количество шагов не может быть отрицательным")
	}
	if weight <= 0 {
		return 0, errors.New("вес не может быть нулевым или отрицательным")
	}
	if height <= 0 {
		return 0, errors.New("рост не может быть нулевым или отрицательным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность не может быть нулевой или отрицательной")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	if meanSpeed == 0 {
		fmt.Println("Невозможно расчитать среднюю скороcть")
	}

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Расчёт потраченных калорий по формуле
	calories := (weight * meanSpeed * durationMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 || height <= 0 || duration <= 0 {
		return 0
	}
	distanceKm := Distance(steps, height)
	durationHours := duration.Hours()
	if durationHours <= 0 {
		return 0
	}
	return distanceKm / durationHours
}

func Distance(steps int, height float64) float64 {
	if steps < 0 || height <= 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient
	totalDistanceMeters := float64(steps) * stepLength
	distanceKilometers := totalDistanceMeters / mInKm
	return distanceKilometers
}
