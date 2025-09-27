package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/sSero-solo/tracker-v2/internal/personaldata"
	"github.com/sSero-solo/tracker-v2/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(input string) error {
	parts := strings.Split(input, ",")
	if len(parts) != 2 {
		return fmt.Errorf("invalid input format")
	}

	originalStepsStr := parts[0]
	originalDurationStr := parts[1]

	stepsStr := strings.TrimSpace(originalStepsStr)
	durationStr := strings.TrimSpace(originalDurationStr)

	if originalStepsStr != stepsStr {
		return fmt.Errorf("invalid steps format")
	}
	if originalDurationStr != durationStr {
		return fmt.Errorf("invalid duration format")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("invalid steps format")
	}

	if steps <= 0 {
		return fmt.Errorf("invalid steps")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("invalid duration format")
	}

	if duration <= 0 {
		return fmt.Errorf("invalid duration")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", fmt.Errorf("invalid steps")
	}
	if ds.Personal.Weight <= 0 {
		return "", fmt.Errorf("invalid weight")
	}
	if ds.Personal.Height <= 0 {
		return "", fmt.Errorf("invalid height")
	}
	if ds.Duration <= 0 {
		return "", fmt.Errorf("invalid duration")
	}

	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories)
	return info, nil
}
