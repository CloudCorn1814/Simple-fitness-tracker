package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"Simple-fitness-tracker/internal/personaldata"
	"Simple-fitness-tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("invalid string format: %s", datastring)
	}
	t.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("steps parsing error: %v", err)
	}

	if t.Steps <= 0 {
		return fmt.Errorf("positive steps value expected: %v", err)
	}

	t.TrainingType = parts[1]

	t.Duration, err = time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("activity duration parsing error: %v", err)
	}
	if t.Duration <= 0 {
		return fmt.Errorf("positive duration value expected")
	}
	return nil
}

func (t Training) ActionInfo() (string, error) {

	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: Ходьба\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.Duration.Hours(), dist, speed, calories), nil

	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.Duration.Hours(), dist, speed, calories), nil

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}
}
