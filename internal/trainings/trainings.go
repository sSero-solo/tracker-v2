package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/sSero-solo/tracker-v2/internal/personaldata"
	"github.com/sSero-solo/tracker-v2/internal/spentenergy"
)

type Training struct {
	Steps        int
	Duration     time.Duration
	TrainingType string
	personaldata.Personal
}

func (t *Training) Parse(input string) error {
	parts := strings.Split(input, ",")
	if len(parts) != 3 {
		return fmt.Errorf("invalid input format")
	}

	stepsStr := strings.TrimSpace(parts[0])
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("invalid steps format")
	}

	if steps <= 0 {
		return fmt.Errorf("invalid steps")
	}

	trainingType := strings.TrimSpace(parts[1])
	if trainingType == "" {
		return fmt.Errorf("invalid training type")
	}

	durationStr := strings.TrimSpace(parts[2])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("invalid duration format")
	}

	if duration <= 0 {
		return fmt.Errorf("invalid duration")
	}

	t.Steps = steps
	t.TrainingType = trainingType
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 {
		return "", fmt.Errorf("invalid steps")
	}
	if t.Personal.Weight <= 0 {
		return "", fmt.Errorf("invalid weight")
	}
	if t.Personal.Height <= 0 {
		return "", fmt.Errorf("invalid height")
	}
	if t.Duration <= 0 {
		return "", fmt.Errorf("invalid duration")
	}

	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var calories float64
	var err error

	trainingType := strings.TrimSpace(strings.ToLower(t.TrainingType))

	switch trainingType {
	case "бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	case "ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	default:
		return "", fmt.Errorf("unknown type of training")
	}

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType)
	result += fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours())
	result += fmt.Sprintf("Дистанция: %.2f км.\n", dist)
	result += fmt.Sprintf("Скорость: %.2f км/ч\n", speed)
	result += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}
