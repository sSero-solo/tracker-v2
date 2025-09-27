package actioninfo

import "fmt"

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, data := range dataset {

		err := dp.Parse(data)
		if err != nil {
			fmt.Printf("Parse error for '%s': %v\n", data, err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("ActionInfo error for '%s': %v\n", data, err)
			continue
		}

		fmt.Println(info)
	}
}
