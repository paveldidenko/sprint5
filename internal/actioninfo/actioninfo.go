package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Printf("ошибка парсинга %q: %v", v, err)
			continue
		}
		result, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка вывода %v", err)
			continue
		}
		fmt.Println(result)
	}
}
