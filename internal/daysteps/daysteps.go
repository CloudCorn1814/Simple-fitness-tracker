package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"Simple-fitness-tracker/internal/personaldata"
	"Simple-fitness-tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("invalid string format: %s", datastring)
	}

	ds.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("steps parsing error: %v", err)
	}

	if ds.Steps <= 0 {
		return fmt.Errorf("positive steps value expected: %v", err)
	}

	ds.Duration, err = time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("training duration parsing error: %v", err)
	}

	if ds.Duration <= 0 {
		return fmt.Errorf("positive duration value expected: %v", ds.Duration)
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		log.Println("calorie calculation error:", err)
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil

}
