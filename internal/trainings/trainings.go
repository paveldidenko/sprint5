package trainings

import (
	"time"
	"strings"
	"errors"
	"strconv"
	"fmt"

	"github.com/Yandex-Practicum/tracker/internal/spentenergy"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	slice := strings.Split(datastring, ",")
	if len(slice) != 3 {
		return errors.New("invalid training data format")
	}
	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	if steps <= 0 {
		return errors.New("invalid steps value")
	}

	t.Steps = steps
	t.TrainingType = slice[1]
	walkDuration, err := time.ParseDuration(slice[2])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if walkDuration <= 0 {
		return errors.New("invalid duration value")		
	}
	t.Duration = walkDuration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
    var err error

	switch t.TrainingType {
	case "Бег":
		calories, err  = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err  = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
    if err != nil {
        return "", err
    }

	info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
        t.TrainingType,
        t.Duration.Hours(),
        distance,
        avgSpeed,
        calories,
    )

    return info, nil
}
