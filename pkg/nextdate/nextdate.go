package nextdate

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

// NextDate вычисляет следующую дату задачи по правилу повторения.
// Если правило пустое или некорректное — возвращает ("", error).
func NextDate(now time.Time, date string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("empty repeat rule")
	}

	d, err := time.Parse(dateFormat, date)
	if err != nil {
		return "", fmt.Errorf("invalid date: %w", err)
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("invalid repeat rule")
	}

	switch parts[0] {
	case "d":
		return nextDay(now, d, parts)
	case "y":
		return nextYear(now, d, parts)
	case "w":
		return nextWeek(now, d, parts)
	case "m":
		return nextMonth(now, d, parts)
	default:
		return "", fmt.Errorf("unknown repeat format: %q", parts[0])
	}
}

func nextDay(now, d time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("d rule requires exactly one number")
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil || n < 1 || n > 400 {
		return "", errors.New("d interval must be 1..400")
	}
	next := d
	for {
		next = next.AddDate(0, 0, n)
		if next.After(now) {
			break
		}
	}
	return next.Format(dateFormat), nil
}

func nextYear(now, d time.Time, parts []string) (string, error) {
	if len(parts) != 1 {
		return "", errors.New("y rule takes no arguments")
	}
	next := d
	for {
		next = next.AddDate(1, 0, 0)
		if next.After(now) {
			break
		}
	}
	return next.Format(dateFormat), nil
}

func nextWeek(now, d time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("w rule requires day list")
	}
	days, err := parseDays(parts[1], 1, 7)
	if err != nil {
		return "", err
	}
	next := d
	for i := 0; i < 7*365; i++ {
		next = next.AddDate(0, 0, 1)
		// ISO: понедельник = 1, воскресенье = 7
		if days[int(next.Weekday()+6)%7+1] && next.After(now) {
			return next.Format(dateFormat), nil
		}
	}
	return "", errors.New("no matching weekday")
}

func nextMonth(now, d time.Time, parts []string) (string, error) {
	if len(parts) != 2 && len(parts) != 3 {
		return "", errors.New("m rule requires day list and optional month list")
	}
	days, err := parseSignedDays(parts[1])
	if err != nil {
		return "", err
	}
	var months map[int]bool
	if len(parts) == 3 {
		m, err := parseDays(parts[2], 1, 12)
		if err != nil {
			return "", err
		}
		months = m
	}

	next := d
	for i := 0; i < 365*10; i++ {
		next = next.AddDate(0, 0, 1)
		if !next.After(now) {
			continue
		}
		if months != nil && !months[int(next.Month())] {
			continue
		}
		if dayMatches(next, days) {
			return next.Format(dateFormat), nil
		}
	}
	return "", errors.New("no matching month day")
}

func parseDays(s string, min, max int) (map[int]bool, error) {
	res := make(map[int]bool)
	for _, p := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < min || n > max {
			return nil, fmt.Errorf("invalid day %q", p)
		}
		res[n] = true
	}
	return res, nil
}

func parseSignedDays(s string) ([]int, error) {
	var res []int
	for _, p := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("invalid day %q", p)
		}
		if n < -2 || n == 0 || n > 31 {
			return nil, fmt.Errorf("day out of range %q", p)
		}
		res = append(res, n)
	}
	return res, nil
}

func dayMatches(t time.Time, days []int) bool {
	lastDay := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day()
	cur := t.Day()
	for _, d := range days {
		if d > 0 && d == cur {
			return true
		}
		if d < 0 && lastDay+d+1 == cur {
			return true
		}
	}
	return false
}
