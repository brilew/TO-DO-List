package api

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func parseCommaInts(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("invalid number %q: %w", p, err)
		}
		result = append(result, n)
	}
	return result, nil
}
func afterNow(date, now time.Time) bool {

	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	return time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC).After(time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC))
}
func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", fmt.Errorf("empty repeat rule")
	}

	parts := strings.Fields(repeat)
	ch := strings.ToLower(parts[0])

	switch ch {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("wrong repeat: %q", repeat)
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("transformation error: %w", err)
		}
		if days < 1 || days > 400 {
			return "", fmt.Errorf("wrong days part: %d", days)
		}
		date, err := time.Parse(dateFormat, dstart)
		if err != nil {
			return "", err
		}
		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateFormat), nil

	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("too more arguments: %q", repeat)
		}
		date, err := time.Parse(dateFormat, dstart)
		if err != nil {
			return "", fmt.Errorf("wrong date parsing: %q", err)
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateFormat), nil

	case "w":
		if len(parts) != 2 {
			return "", fmt.Errorf("wrong len of parts: %d", len(parts))
		}
		daysOfWeek, err := parseCommaInts(parts[1])
		if err != nil {
			return "", fmt.Errorf("parsing error: %q", err)
		}
		for _, dd := range daysOfWeek {
			if dd < 1 || dd > 7 {
				return "", fmt.Errorf("wrong day of week")
			}
		}
		date, err := time.Parse(dateFormat, dstart)
		if err != nil {
			return "", fmt.Errorf("wrong date parsing: %q", err)
		}
		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) {
				continue
			}
			day := int(date.Weekday())
			if day == 0 {
				day = 7
			}
			// надо найти  в цикле не совпадает ли с указаным днем текущая дата
			if slices.Contains(daysOfWeek, day) {
				return date.Format(dateFormat), nil
			}

		}

	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", fmt.Errorf("invalid m rule: %q", repeat)
		}

		// Дни месяца: parts[1]
		days, err := parseCommaInts(parts[1])
		if err != nil {
			return "", fmt.Errorf("parsing days: %w", err)
		}
		var day [35]bool // сдвиг +2: -2→0, -1→1, 1→3, ..., 31→33
		for _, d := range days {
			if d < -2 || d == 0 || d > 31 {
				return "", fmt.Errorf("invalid day of month: %d", d)
			}
			day[d+2] = true
		}

		// Месяцы: parts[2] опционально
		var month [13]bool
		if len(parts) == 3 {
			months, err := parseCommaInts(parts[2])
			if err != nil {
				return "", fmt.Errorf("parsing months: %w", err)
			}
			for _, m := range months {
				if m < 1 || m > 12 {
					return "", fmt.Errorf("invalid month: %d", m)
				}
				month[m] = true
			}
		} else {
			for m := 1; m <= 12; m++ {
				month[m] = true
			}
		}

		date, err := time.Parse(dateFormat, dstart)
		if err != nil {
			return "", fmt.Errorf("wrong dstart: %w", err)
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) {
				continue
			}
			if !month[int(date.Month())] {
				continue
			}
			lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
			d := date.Day()
			if day[d+2] ||
				(day[-1+2] && d == lastDay) ||
				(day[-2+2] && d == lastDay-1) {
				return date.Format(dateFormat), nil
			}
		}
	default:
		return "", fmt.Errorf("unsupported repeat rule: %q", ch)
	}
}
