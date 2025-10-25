package spentenergy

import (
	"fmt"
	"time"
)

const (
	mInKm                      = 1000
	minInH                     = 60
	stepLengthCoefficient      = 0.45
	walkingCaloriesCoefficient = 0.5
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("invalid number of steps provided")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("invalid activity duration value provided")
	}

	if height <= 0 {
		return 0, fmt.Errorf("invalid height value provided")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value provided")
	}

	runningSpentCalories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, fmt.Errorf("calories calculation error")
	}

	return runningSpentCalories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("invalid number of steps provided")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("invalid activity duration value provided")
	}

	if height <= 0 {
		return 0, fmt.Errorf("invalid height value provided")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value provided")
	}

	return (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	return (float64(steps) * (height * stepLengthCoefficient)) / mInKm
}
