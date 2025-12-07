package spentenergy

import (
	"errors"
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
	if steps <= 0 {
		return 0, errors.New("the number of steps cannot be a negative number or zero")
	}

	if weight <= 0 {
		return 0, errors.New("the weight cannot be a negative number or zero")
	}

	if height <= 0 {
		return 0, errors.New("height cannot be a negative number or zero")
	}

	if duration <= 0 {
		return 0, errors.New("the running time cannot be a negative number or zero")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()

	return ((weight * meanSpeed * durationMin) / minInH) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("the number of steps cannot be a negative number or zero")
	}

	if weight <= 0 {
		return 0, errors.New("the weight cannot be a negative number or zero")
	}

	if height <= 0 {
		return 0, errors.New("height cannot be a negative number or zero")
	}

	if duration <= 0 {
		return 0, errors.New("the running time cannot be a negative number or zero")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()

	return (weight * meanSpeed * durationMin) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)

	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	return (float64(steps) * height * stepLengthCoefficient) / mInKm
}
