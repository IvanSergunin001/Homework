package spentcalories

import (
	"time"
	"errors"
	"strconv"
	"strings"
	"fmt"
	"log"
)


var (
	ErrInvalidValue = errors.New("Время не может меньше или равно нулю") 
	ErrStepZeroValue = errors.New("Количество шагов не может быть меньше или равно нулю") 
	ErrTypeChange = errors.New("Нельзя сменить тип переменной") 
	ErrIncorrectValue = errors.New("Некоректное значение параметра")
	ErrLen = errors.New("Неправильно количество параметров") 
	ErrIncorrectSportType = errors.New("неизвестный тип тренировки") 
	ErrTime = errors.New("Ошибка при смене типа") 
	ErrEmptyInput = errors.New("Пустой ввод") 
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
	if len(data) == 0 {
		return 0, "", 0, ErrEmptyInput
	}

	words := strings.Fields(data)

	//Я не знал как определить, разделяется слово пробелом или нет. Поэтому сделал так: если строка с пробелами то она делится по пробелам, но если нет, то по запятым
	if len(words) == 1 {
		wordsReverse := strings.Join(words, "")
		words = strings.Split(wordsReverse, ",")
		if len(words) != 3 {
			return 0, "", 0, ErrLen
		}
	}

	stepCount, err := strconv.Atoi(words[0])
	if err != nil{
		return 0, "", 0, ErrTypeChange
	}

	if stepCount <= 0 {
		return 0, "", 0, ErrStepZeroValue
	}
	
	activityTime, err := time.ParseDuration(words[2]) 
	if err != nil {
		return 0, "", 0, ErrTime
	}

	activityType := words[1]

	if activityTime <= 0 {
		return 0, "", 0, ErrInvalidValue
	}
	return stepCount, activityType, activityTime, nil

}

func distance(steps int, height float64) float64 {
	var stepLength float64
	stepLength = height * stepLengthCoefficient
	distanceInKm := (stepLength * float64(steps)) / float64(mInKm)
	return distanceInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distanceInKm := distance(steps, height)
	durationHours := duration.Hours()
	averageSpeed := distanceInKm / durationHours
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	stepCount, sportType, walkTime, err := parseTraining(data)
	    if err != nil {
			log.Println("текст", err)
			return "", err
    }

	switch sportType {
	case "Ходьба":
		averageSpeed := meanSpeed(stepCount, height, walkTime)
		caloriesCount, _:= WalkingSpentCalories(stepCount, weight, height, walkTime) 
		distanceInKm := distance(stepCount, height)
		report := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", sportType, walkTime.Hours(), distanceInKm, averageSpeed, caloriesCount)
		return report, nil
	case "Бег":
		averageSpeed := meanSpeed(stepCount, height, walkTime)
		caloriesCount, _:= RunningSpentCalories(stepCount, weight, height, walkTime) 
		distanceInKm := distance(stepCount, height)
		report := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", sportType, walkTime.Hours(), distanceInKm, averageSpeed, caloriesCount)
		return report, nil
	default:
		return "", ErrIncorrectSportType
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrIncorrectValue
	}

	averageSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	caloriesCount := (weight * averageSpeed * durationInMinutes) / minInH
	return caloriesCount, nil 
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrIncorrectValue
	}

	averageSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	caloriesCount := (weight * averageSpeed * durationInMinutes) / minInH 
	return (caloriesCount * walkingCaloriesCoefficient), nil
}
