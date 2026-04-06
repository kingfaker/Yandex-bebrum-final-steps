package Quest_2

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

func currentDayOfTheWeek() string {
	now := TimeNow()
	day := now.Weekday()
	switch day {
	case time.Monday:
		return "Понедельник"
	case time.Tuesday:
		return "Вторник"
	case time.Wednesday:
		return "Среда"
	case time.Thursday:
		return "Четверг"
	case time.Friday:
		return "Пятница"
	case time.Saturday:
		return "Суббота"
	case time.Sunday:
		return "Воскресенье"
	}
	return "Ошимбка"
}

func dayOrNight() string {
	now := TimeNow()
	night := now.Hour()
	if night >= 10 || night <= 22 {
		return "День"
	} else if night <= 10 || night >= 22 {
		return "Ночь"
	}
	return "Ошимбка"
}

func nextFriday() string {
	now := TimeNow()
	day := now.Weekday()
	switch day {
	case time.Monday:
		return "4"
	case time.Tuesday:
		return "3"
	case time.Wednesday:
		return "2"
	case time.Thursday:
		return "1"
	case time.Friday:
		return "0"
	case time.Saturday:
		return "6"
	case time.Sunday:
		return "5"
	}
	return ""
}

func CheckCurrentDayOfTheWeek(answer string) bool {
	if strings.ToLower(answer) == strings.ToLower(currentDayOfTheWeek()) {
		return true
	} else if strings.ToLower(answer) != strings.ToLower(currentDayOfTheWeek()) {
		return false
	}
	return false
}

func CheckNowDayOrNight(answer string) (bool, error) {
	if utf8.RuneCountInString(answer) != 4 {
		return false, errors.New("исправь свой ответ, а лучше ложись поспать")
	}
	if strings.ToLower(answer) == strings.ToLower(dayOrNight()) {
		return true, nil
	} else if strings.ToLower(answer) != strings.ToLower(dayOrNight()) {
		return false, nil
	}
	return false, errors.New("Что то не так")
}
