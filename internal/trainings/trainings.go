package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps                 int
	TrainingType          string
	Duration              time.Duration
	personaldata.Personal // Встроенная структура
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return errors.New("некорректный формат: ожидается 3 поля (шаги, тип, длительность)")
	}

	//Шаги
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return errors.New("невозможно преобразовать шаги: не целое число")
	}
	if steps == 0 {
		return errors.New("количество шагов не может быть нулевым")
	}
	if steps < 0 {
		return errors.New("количество шагов не может быть отрицательным")
	}
	t.Steps = steps // записываем в структуру

	// Записываем тип тренировки
	t.TrainingType = parts[1]

	// Длительность
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return errors.New("невозможно распарсить длительность: " + err.Error())
	}
	if duration <= 0 {
		return errors.New("длительность должна быть больше нуля")
	}
	t.Duration = duration // Записал в структуру

	// 6. Если успешно ,то возвращаем nil
	return nil
}

func (t Training) ActionInfo() (string, error) {
	//Рассчитываем дистанцию
	distance := spentenergy.Distance(t.Steps, t.Height)

	//Средняя скорость
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// для удобства
	var calories float64
	var err error

	// Чекаем тип тренировки и считаем калории
	switch t.TrainingType {
	case "Бег", "бег", "Running", "running":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	case "Ходьба", "ходьба", "Walking", "walking":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	result := fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`,
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories)

	return result, nil
}
