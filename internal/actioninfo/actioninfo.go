package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		// Парсим данные
		err := dp.Parse(data)
		if err != nil {
			log.Println("Data parsing error:", err)
			continue
		}

		// Формируем и выводим строку с информацией об активности
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("Error in generating information:", err)
			continue
		}
		fmt.Println(info)
	}
}
