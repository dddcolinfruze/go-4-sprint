package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {

	parsedData := strings.Split(data, ",")

	if len(parsedData) != 3 {
		return 0, "", 0, errors.New("длина parsedData должа равняться трем")
	}

	steps, err := strconv.Atoi(parsedData[0])

	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("количество шагов должно быть больше нуля")
	}

	duration, err := time.ParseDuration(parsedData[2])

	if err != nil {
		return 0, "", 0, err
	}

	if duration <= 0 {
		return 0, "", 0, errors.New("длительность тренировки должна быть больше нуля")
	}

	return steps, parsedData[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distance := stepLength * float64(steps)
	return distance / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)
	averageSpeed := dist / duration.Hours()
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, activity, duration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return "", errors.New("ошибка")
	}

	dist := distance(steps, height)
	avSpeed := meanSpeed(steps, height, duration)

	switch activity {

	case "Бег":
		calories, err := RunningSpentCalories(steps, weight, height, duration)

		if err != nil {
			return "", err
		}

		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), dist, avSpeed, calories), nil

	case "Ходьба":
	
		calories, err := WalkingSpentCalories(steps, weight, height, duration)

		if err != nil {
			return "", err
		}

		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), dist, avSpeed, calories), nil

	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, errors.New("значение steps должно быть больше нуля")
	}

	if weight <= 0 {
		return 0, errors.New("значение weight должно быть больше нуля")
	}

	if height <= 0 {
		return 0, errors.New("значение height должно быть больше нуля")
	}

	if duration <= 0 {
		return 0, errors.New("значение duration должно быть больше нуля")
	}

	avSpeed := meanSpeed(steps, height, duration)
	calories := (weight * avSpeed * duration.Minutes()) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("ошибка")
	}

	avSpeed := meanSpeed(steps, height, duration)
	calories := (weight * avSpeed * duration.Minutes()) / minInH
	caloriesCorrected := calories * walkingCaloriesCoefficient

	return caloriesCorrected, nil
}
