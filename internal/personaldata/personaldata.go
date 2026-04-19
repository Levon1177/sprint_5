package personaldata

import "fmt"

type Personal struct {
	// TODO: добавить поля
	Name   string
	Height float64
	Weight float64
}

func (p Personal) Print() {
	fmt.Printf("Имя: %v\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
}
