package api

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("empty repeat")
	}
	start, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid start date")
	}

	parts := strings.Fields(repeat)
	rule := parts[0]

	switch rule {
	case "y":
		for {
			start = start.AddDate(1, 0, 0)
			if afterNow(start, now) {
				return start.Format(DateFormat), nil
			}
		}

	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid repeat format")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n < 1 || n > 400 {
			return "", fmt.Errorf("invalid day interval")
		}
		for {
			start = start.AddDate(0, 0, n)
			if afterNow(start, now) {
				return start.Format(DateFormat), nil
			}
		}

	case "w":
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid repeat format")
		}
		return nextWeekday(now, start, parts[1])

	case "m":
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid repeat format")
		}
		return nextMonthday(now, start, parts[1:])

	default:
		return "", fmt.Errorf("unsupported repeat format")
	}
}

func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	if y1 > y2 {
		return true
	}
	if y1 == y2 && m1 > m2 {
		return true
	}
	if y1 == y2 && m1 == m2 && d1 > d2 {
		return true
	}
	return false
}

func nextWeekday(now, start time.Time, days string) (string, error) {
	arr := strings.Split(days, ",")
	valid := make(map[int]bool)
	for _, d := range arr {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		n, err := strconv.Atoi(d)
		if err != nil || n < 1 || n > 7 {
			return "", fmt.Errorf("invalid weekday: %s", d)
		}
		valid[n] = true
	}
	if len(valid) == 0 {
		return "", fmt.Errorf("no valid weekdays")
	}

	date := start
	for {
		date = date.AddDate(0, 0, 1)
		wd := int(date.Weekday())
		if wd == 0 {
			wd = 7
		}
		if valid[wd] && afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func nextMonthday(now, start time.Time, parts []string) (string, error) {
	dayParts := strings.Split(parts[0], ",")
	var monthParts []string
	if len(parts) > 1 {
		monthParts = strings.Split(parts[1], ",")
	}

	validDays := make(map[int]bool)
	for _, s := range dayParts {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil || n == 0 || n < -31 || n > 31 {
			return "", fmt.Errorf("invalid day: %s", s)
		}
		if n < 0 && n != -1 && n != -2 {
			return "", fmt.Errorf("invalid negative day: %d", n)
		}
		validDays[n] = true
	}

	validMonths := make(map[int]bool)
	if len(monthParts) > 0 {
		for _, s := range monthParts {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 12 {
				return "", fmt.Errorf("invalid month: %s", s)
			}
			validMonths[n] = true
		}
	}

	date := start
	for {
		date = date.AddDate(0, 0, 1)
		y, m, d := date.Date()
		if len(validMonths) > 0 && !validMonths[int(m)] {
			continue
		}
		if matchesMonthDay(y, m, d, validDays) && afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

func matchesMonthDay(year int, month time.Month, day int, validDays map[int]bool) bool {
	for n := range validDays {
		if n > 0 && day == n {
			return true
		}
		if n < 0 {
			last := lastDayOfMonth(year, month)
			if day == last+n+1 {
				return true
			}
		}
	}
	return false
}

func lastDayOfMonth(year int, month time.Month) int {
	t := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	return t.Day()
}

func NextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	d := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "invalid now", http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, d, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := fmt.Fprint(w, next); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
