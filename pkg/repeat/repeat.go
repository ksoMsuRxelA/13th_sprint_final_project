package repeat

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func afterNow(date, now time.Time) bool {
	date = date.In(now.Location()) // in order to the same timezone

	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()

	if y1 != y2 {
		return y1 > y2
	}
	if m1 != m2 {
		return m1 > m2
	}
	return d1 > d2
}

func validateRule(rule string) error {
	if rule == "" {
		return fmt.Errorf("invalid repeat rule: empty rule spotted.\n")
	}
	raw := strings.TrimSpace(rule)

	parts := strings.Split(raw, " ")
	if !lettersSet.In(parts[0]) {
		return fmt.Errorf("invalid repeat rule: wrong letter. got: %q\n", parts[0])
	}

	switch data := strings.Join(parts[1:], " "); parts[0] {
	case "y":
		if len(parts) > 1 {
			return fmt.Errorf("invalid repeat rule: excessive data after \"y\". got: %q\n", data)
		}
	case "d":
		if len(parts) != 2 {
			return fmt.Errorf("invalid repeat rule: excessive or insufficient data after \"d\". got: %q\n", data)
		}

		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("invalid repeat rule: something went wrong during converting number of days. got: %q\n", parts[1])
		}

		if days <= 0 || days > daysLimit {
			return fmt.Errorf("invalid repeat rule: unsupported number of days. got: %q\n", parts[1])
		}
	case "w":
		if len(parts) != 2 {
			return fmt.Errorf("invalid repeat rule: excessive or insufficient data after \"w\". got: %q\n", data)
		}

		wdaysStr := strings.Split(parts[1], ",")

		for _, wdayStr := range wdaysStr {
			if !weekdaysSet.In(wdayStr) {
				return fmt.Errorf("invalid repeat rule: unsupported weekday number. got: %q\n", wdayStr)
			}

			if count := strings.Count(parts[1], wdayStr); count > 1 { // cuz single-digit values
				return fmt.Errorf("invalid repeat rule: duplicated weekday spotted. got: %q\n", parts[1])
			}
		}
	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return fmt.Errorf("invalid repeat rule: excessive or insufficient data after \"m\". got: %q\n", data)
		}

		daysStr := strings.Split(parts[1], ",")

		seenDays := make(set, len(daysStr))
		for _, dayStr := range daysStr {
			if !daysSet.In(dayStr) {
				return fmt.Errorf("invalid repeat rule: unsupported day number. got: %q\n", dayStr)
			}

			if seenDays.In(dayStr) {
				return fmt.Errorf("invalid repeat rule: duplicated day spotted. got: %q\n", parts[1])
			}
			seenDays[dayStr] = struct{}{}
		}

		if len(parts) == 3 {
			monthsStr := strings.Split(parts[2], ",")
			seenMonths := make(set, len(monthsStr))

			for _, monthStr := range monthsStr {
				if !monthsSet.In(monthStr) {
					return fmt.Errorf("invalid repeat rule: unsupported month number. got: %q\n", monthStr)
				}

				if seenMonths.In(monthStr) {
					return fmt.Errorf("invalid repeat rule: duplicated month spotted. got: %q\n", parts[2])
				}
				seenMonths[monthStr] = struct{}{}
			}
		}
	}

	return nil
}

func normalizeWday(date time.Time) string {
	wday := date.Weekday()
	if wday == 0 {
		return strconv.Itoa(int(time.Saturday) + 1)
	}
	return strconv.Itoa(int(wday))
}

func NextDate(now time.Time, dstart, repeat string) (string, error) {
	if err := validateRule(repeat); err != nil {
		return "", err
	}

	date, err := time.Parse(layout, dstart)
	if err != nil {
		return "", fmt.Errorf("can't parse dstart string into time.Time: %v\n", err)
	}

	parts := strings.Split(strings.TrimSpace(repeat), " ")

	switch parts[0] {
	case "y":
		for !afterNow(date, now) {
			date = date.AddDate(1, 0, 0)
		}
	case "d":
		N, _ := strconv.Atoi(parts[1]) // cuz validateRule() is passed

		for !afterNow(date, now) {
			date = date.AddDate(0, 0, N)
		}
	case "w":
		wdaysStr := strings.Split(parts[1], ",")
		wdaysStrSet := make(set, len(wdaysStr))

		for _, wdayStr := range wdaysStr {
			wdaysStrSet[wdayStr] = struct{}{}
		}

		wday := normalizeWday(date)
		for !afterNow(date, now) || !wdaysStrSet.In(wday) {
			date = date.AddDate(0, 0, 1)
			wday = normalizeWday(date)
		}
	case "m":
		allowedDays := make([]bool, 32)
		allowedMonths := make([]bool, 13)

		for i := 1; i <= 12; i++ {
			allowedMonths[i] = true
		}

		dayTokens := strings.Split(parts[1], ",")
		for _, tok := range dayTokens {
			tok = strings.TrimSpace(tok)
			switch tok {
			case "-1", "-2":
			default:
				d, err := strconv.Atoi(tok)
				if err != nil || d < 1 || d > 31 {
					return "", fmt.Errorf("bad month day: %q", tok)
				}
				allowedDays[d] = true
			}
		}

		hasMinus1, hasMinus2 := false, false
		for _, tok := range dayTokens {
			switch strings.TrimSpace(tok) {
			case "-1":
				hasMinus1 = true
			case "-2":
				hasMinus2 = true
			}
		}

		if len(parts) == 3 {
			for i := 1; i <= 12; i++ {
				allowedMonths[i] = false
			}

			monthTokens := strings.Split(parts[2], ",")
			for _, tok := range monthTokens {
				tok = strings.TrimSpace(tok)
				m, err := strconv.Atoi(tok)
				if err != nil || m < 1 || m > 12 {
					return "", fmt.Errorf("bad month: %q", tok)
				}
				allowedMonths[m] = true
			}
		}

		lastDayOfMonth := func(t time.Time) int {
			y, m, _ := t.Date()
			return time.Date(y, m+1, 0, 0, 0, 0, 0, t.Location()).Day()
		}

		limit := 366 * 8
		for range limit {
			day := date.Day()
			month := int(date.Month())

			allowed := false
			if allowedMonths[month] {
				if day >= 1 && day <= 31 && allowedDays[day] {
					allowed = true
				}

				if !allowed && (hasMinus1 || hasMinus2) {
					ld := lastDayOfMonth(date)
					if hasMinus1 && day == ld {
						allowed = true
					} else if hasMinus2 && day == ld-1 {
						allowed = true
					}
				}
			}

			if afterNow(date, now) && allowed {
				return date.Format(layout), nil
			}

			date = date.AddDate(0, 0, 1)
		}

		return "", fmt.Errorf("cannot find next date for rule %q", repeat)
	}

	return date.Format(layout), nil
}
