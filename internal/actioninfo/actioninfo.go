package actioninfo

import (
	"fmt"
	"log"
	"strings"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {
		// Копируем значение, чтобы не менять оригинал
		data = strings.TrimSpace(data)
		if data == "" {
			fmt.Printf("Предупреждение: пустая строка в позиции %d, пропускаем\n", i)
			continue
		}

		// Парсим данные
		err := dp.Parse(data)
		if err != nil {
			log.Printf("Ошибка парсинга в позиции %d: %v\n", i, err)
			continue // Переходим к следующей итерации
		}

		// Получаем информационную строку
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка при генерации отчёта в позиции %d: %v\n", i, err)
			continue
		}

		fmt.Println(info)
	}
}
