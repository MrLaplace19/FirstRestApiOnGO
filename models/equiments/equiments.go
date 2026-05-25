package equiments

import "fmt"

type Equiments struct {
	//Кирка
	Pix bool

	//Вентиляиция
	Ven bool

	//Вагонетки
	Troll bool
}

const (
	Pix_buy   int64 = 3000
	Ven_buy   int64 = 15000
	Troll_buy int64 = 50000
)

type EquimentType string

const (
	EquimentTypePix   EquimentType = "pix"
	EquimentTypeVen   EquimentType = "ven"
	EquimentTypeTroll EquimentType = "troll"
)

func (e *Equiments) BuyPix() {
	e.Pix = true
	fmt.Println("Кирка куплена")
}

func (e *Equiments) BuyVen() {
	e.Ven = true
	fmt.Println("Вентиляция куплена")
}

func (e *Equiments) BuyTrol() {
	e.Troll = true
	fmt.Println("Вагонетки куплены")
}
