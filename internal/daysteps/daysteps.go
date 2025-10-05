package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"go1fl-4-sprint-final/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	strSlice := strings.Split(data, ",")
	if len(strSlice) == 2 {
		steps, err := strconv.Atoi(strSlice[0])
		if err != nil {
			return 0, 0, err
		}
		if steps <= 0 {
			return 0, 0, errors.New("invalid input data")
		}

		duration, err := time.ParseDuration(strSlice[1])
		if err != nil {
			return 0, 0, err
		}
		if duration <= 0 {
			return 0, 0, errors.New("invalid input data")
		}
		return steps, duration, nil
	}
	return 0, 0, errors.New("invalid input data")
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}
	distance := float64(steps) * stepLength / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
