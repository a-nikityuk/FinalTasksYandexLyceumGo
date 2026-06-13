package main

import (
	"errors"
	// "fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// func main() {
// 	fmt.Println(currentDayOfTheWeek())
// 	fmt.Println(dayOrNight())
// 	fmt.Println(nextFriday())
// }

var daysRu = map[time.Weekday]string{
	time.Monday:    "Понедельник",
	time.Tuesday:   "Вторник",
	time.Wednesday: "Среда",
	time.Thursday:  "Четверг",
	time.Friday:    "Пятница",
	time.Saturday:  "Суббота",
	time.Sunday:    "Воскресенье",
}

var (
	curTime        = time.Now()
	IncorrectRunes = errors.New("исправь свой ответ, а лучше ложись поспать")
)

func currentDayOfTheWeek() string {
	return daysRu[curTime.Weekday()]
}

func dayOrNight() string {
	curHour := curTime.Hour()
	if curHour >= 10 && curHour <= 22 {
		return "День"
	}
	return "Ночь"
}

func nextFriday() int {
	curWeekDay := int(curTime.Weekday())
	if curWeekDay <= 5 {
		return 5 - curWeekDay
	}
	return 5 + (7 - curWeekDay)
}

func CheckCurrentDayOfTheWeek(answer string) bool {
	if strings.EqualFold(answer, currentDayOfTheWeek()) {
		return true
	}
	return false
}

func CheckNowDayOrNight(answer string) (bool, error) {
	runes := utf8.RuneCountInString(answer)
	if runes != 4 {
		return false, IncorrectRunes
	} else if strings.EqualFold(answer, dayOrNight()) {
		return true, nil
	}
	return false, nil
}
