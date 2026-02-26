package daysteps

import (
	"time"
	"strconv"
	"strings"
	"errors"
	"fmt"
	"log"
	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

var (
	ErrTypeChange = errors.New("Нельзя сменить тип переменной") //
	ErrStepZeroValue = errors.New("Количество шагов не может быть меньше или равно нулю") //
	ErrTime = errors.New("Ошибка при смене типа") //
	ErrInvalidValue = errors.New("Время не может меньше или равно нулю") //
	ErrLen = errors.New("Неправильно количество параметров") //
	ErrEmptyInput = errors.New("Пустой ввод") //
	ErrSpace = errors.New("Первый символ это пробел") //
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	if len(data) == 0 {
		return 0, 0, ErrEmptyInput
	}

	if data[0] == ' ' {
		return 0, 0, ErrSpace
	}
	words := strings.Fields(data)
	
	//Я не знал как определить, разделяется слово пробелом или нет. Поэтому сделал так: если строка с пробелами то она делится по пробелам, но если нет, то по запятым
	if len(words) == 1 {
		wordsReverse := strings.Join(words, "")
		words = strings.Split(wordsReverse, ",")
		if len(words) != 2 {
			return 0, 0, ErrLen
		}
	}

	stepCount, err := strconv.Atoi(words[0])
	if err != nil{
		return 0, 0, ErrTypeChange
	}

	if stepCount <= 0 {
		return 0, 0, ErrStepZeroValue
	}
	
	walkTime, err := time.ParseDuration(words[1]) 
	if err != nil {
		return 0, 0, ErrTime
	}

	if walkTime <= 0 {
		return 0, 0, ErrInvalidValue
	}
	return stepCount, walkTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	stepCount, walkTime, err := parsePackage(data)
	if err != nil {
        log.Println("текст", err)
		return ""
	}
	
	if stepCount <= 0 {
		return ""
	}
	
	distance := (float64(stepCount) * stepLength) / float64(mInKm)
	calories, err := spentcalories.WalkingSpentCalories(stepCount, weight, height, walkTime)
	if err != nil {
        err = fmt.Errorf("ошибка в ходе выполнения программы: %v", err)
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", stepCount, distance, calories)
}
