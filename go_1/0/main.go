package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	var dateStr, name, surname, patronymic string
	var a, b, c float64

	fmt.Scan(&dateStr)
	fmt.Scan(&name)
	fmt.Scan(&surname)
	fmt.Scan(&patronymic)
	fmt.Scan(&a, &b, &c)

	layout := "02.01.2006"
	startDate, err := time.Parse(layout, dateStr)
	if err != nil {
		panic(err)
	}

	signDate := startDate.AddDate(0, 0, 15)

	total := a + b + c
	rubles := int(math.Floor(total))
	kopecks := int(math.Round((total - float64(rubles)) * 100))

	fmt.Printf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\n", surname, name, patronymic)
	fmt.Printf("Дата подписания договора: %s. ", signDate.Format("02.01.2006"))
	fmt.Printf("Просим вас подойти в офис в любое удобное для вас время в этот день.\n")
	fmt.Printf("Общая сумма выплат составит %d руб. %d коп.\n\n", rubles, kopecks)
	fmt.Println("С уважением,\nГл. бух. Иванов А.Е.")
}
