package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps                 int           // Количество шагов за день
	Duration              time.Duration // Общая длительность активности (например, ходьбы)
	personaldata.Personal               // Встроенная структура из пакета personaldata
}

func (ds *DaySteps) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("некорректный формат данных: ожидается 2 поля (шаги, длительность)")
	}

	// Парсим количество шагов
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return errors.New("невозможно преобразовать количество шагов: не целое число")
	}
	if steps == 0 {
		return errors.New("количество шагов не может быть нулевым")
	}
	if steps < 0 {
		return errors.New("количество шагов не может быть отрицательным")
	}
	ds.Steps = steps

	// Парсим длительность
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return errors.New("невозможно распарсить длительность: " + err.Error())
	}
	if duration == 0 {
		return errors.New("длительность не может быть нулевой")
	}
	if duration < 0 {
		return errors.New("длительность не может быть отрицательной")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// Считаем дистанцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Калории при ходьбе
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`,
		ds.Steps,
		distance,
		calories)

	return result, nil
}
