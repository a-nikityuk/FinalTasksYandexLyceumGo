package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	var date, name, surname, lastName string
	var firstSum, secondSum, thirdSum float64

	fmt.Scan(&date, &name, &surname, &lastName, &firstSum, &secondSum, &thirdSum)

	curDate, _ := time.Parse("02.01.2006", date)
	year := curDate.Year()
	months := curDate.Month()
	days := curDate.Day() + 15

	allsum := math.Floor(firstSum) + math.Floor(secondSum) + math.Floor(thirdSum)
	allSumKope := math.Round((((firstSum - math.Floor(firstSum)) + (secondSum - math.Floor(secondSum)) + (thirdSum - math.Floor(thirdSum))) * 100))

	fmt.Printf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\nДата подписания договора: %d.%02d.%d. Просим вас подойти в офис в любое удобное для вас время в этот день.\nОбщая сумма выплат составит %d руб. %d коп.\n", surname, name, lastName, days, months, year, int(allsum), int(allSumKope))
	fmt.Println()
	fmt.Println("С уважением,\nГл. бух. Иванов А.Е.")
}
