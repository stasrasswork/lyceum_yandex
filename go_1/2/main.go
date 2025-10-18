package main

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

func TimeNow() time.Time {
	return time.Now()
}
func currentDayOfTheWeek() string {
	days := map[time.Weekday]string{
		time.Monday:    "Понедельник",
		time.Tuesday:   "Вторник",
		time.Wednesday: "Среда",
		time.Thursday:  "Четверг",
		time.Friday:    "Пятница",
		time.Saturday:  "Суббота",
		time.Sunday:    "Воскресенье",
	}
	return days[TimeNow().Weekday()]
}

func dayOrNight() string {
	h := TimeNow().Hour()
	if h >= 10 && h <= 22 {
		return "День"
	}
	return "Ночь"
}

func nextFriday() int {
	today := TimeNow().Weekday()
	diff := (int(time.Friday) - int(today) + 7) % 7
	return diff
}

func CheckCurrentDayOfTheWeek(answer string) bool {
	actual := strings.ToLower(currentDayOfTheWeek())
	return strings.ToLower(answer) == actual
}

func CheckNowDayOrNight(answer string) (bool, error) {
	if utf8.RuneCountInString(answer) != 4 {
		return false, errors.New("исправь свой ответ, а лучше ложись поспать")
	}
	actual := strings.ToLower(dayOrNight())
	return strings.ToLower(answer) == actual, nil
}
