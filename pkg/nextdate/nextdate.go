package nextdate

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/db"
)

func AfterNow(date, now time.Time) bool {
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

func ValidateRule(rule string) error {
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
			return fmt.Errorf("invalid rule: exessive or insufficient data after \"w\". got: %q", data)
		}

		wdaysStr := strings.Split(parts[1], ",")

		seen := make(setInt, len(wdaysStr))
		for _, wdayStr := range wdaysStr {
			wdayStr = strings.TrimSpace(wdayStr)

			n, err := strconv.Atoi(wdayStr)
			if err != nil {
				return fmt.Errorf("invalid rule: unsupported weekday number. got: %q", wdayStr)
			}
			if n < 1 || n > 7 {
				return fmt.Errorf("invalid rule: unsupported weekday number. got: %q", wdayStr)
			}
			if seen.In(n) {
				return fmt.Errorf("invalid rule: duplicated weekday spotted. got: %q", parts[1])
			}
			seen[n] = struct{}{}
		}
	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return fmt.Errorf("invalid rule: exessive or insufficient data after \"m\". got: %q", data)
		}

		daysStr := strings.Split(parts[1], ",")

		seenDays := make(setInt, len(daysStr))
		for _, dayStr := range daysStr {
			dayStr = strings.TrimSpace(dayStr)

			d, err := strconv.Atoi(dayStr)
			if err != nil {
				return fmt.Errorf("invalid rule: unsupported day number. got: %q", dayStr)
			}
			if !daysSet.In(d) {
				return fmt.Errorf("invalid rule: unsupported day number. got: %q", dayStr)
			}
			if seenDays.In(d) {
				return fmt.Errorf("invalid rule: duplicated day spotted. got: %q", parts[1])
			}
			seenDays[d] = struct{}{}
		}

		if len(parts) == 3 {
			monthsStr := strings.Split(parts[2], ",")

			seenMonths := make(setInt, len(monthsStr))
			for _, monthStr := range monthsStr {
				monthStr = strings.TrimSpace(monthStr)

				m, err := strconv.Atoi(monthStr)
				if err != nil {
					return fmt.Errorf("invalid rule: unsupported month number. got: %q", monthStr)
				}
				if !monthsSet.In(m) {
					return fmt.Errorf("invalid rule: unsupported month number. got: %q", monthStr)
				}
				if seenMonths.In(m) {
					return fmt.Errorf("invalid rule: duplicated month spotted. got: %q", parts[2])
				}
				seenMonths[m] = struct{}{}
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
	if err := ValidateRule(repeat); err != nil {
		return "", err
	}

	date, err := time.Parse(db.Layout, dstart)
	if err != nil {
		return "", fmt.Errorf("can't parse dstart string into time.Time: %v\n", err)
	}

	parts := strings.Split(strings.TrimSpace(repeat), " ")

	switch parts[0] {
	case "y":
		date = date.AddDate(1, 0, 0)
		for !AfterNow(date, now) {
			date = date.AddDate(1, 0, 0)
		}
	case "d":
		N, _ := strconv.Atoi(parts[1]) // cuz validateRule() is passed

		date = date.AddDate(0, 0, N)
		for !AfterNow(date, now) {
			date = date.AddDate(0, 0, N)
		}
	case "w":
		wdaysStr := strings.Split(parts[1], ",")
		wdaysStrSet := make(setStr, len(wdaysStr))

		for _, wdayStr := range wdaysStr {
			wdaysStrSet[wdayStr] = struct{}{}
		}

		wday := normalizeWday(date)
		for !AfterNow(date, now) || !wdaysStrSet.In(wday) {
			date = date.AddDate(0, 0, 1)
			wday = normalizeWday(date)
		}
	case "m":
		dayTokens := strings.Split(parts[1], ",")
		allowedDays := make(setInt, len(dayTokens))
		hasMinus1, hasMinus2 := false, false

		for _, tok := range dayTokens {
			tok = strings.TrimSpace(tok)
			d, err := strconv.Atoi(tok)
			if err != nil {
				return "", fmt.Errorf("bad month day: %q", tok)
			}

			if d == -1 {
				hasMinus1 = true
			} else if d == -2 {
				hasMinus2 = true
			} else if d < 1 || d > 31 {
				return "", fmt.Errorf("bad month day: %q", tok)
			}
			allowedDays[d] = struct{}{}
		}

		allowedMonths := make(setInt)
		if len(parts) == 3 {
			monthTokens := strings.Split(parts[2], ",")
			allowedMonths = make(setInt, len(monthTokens))
			for _, tok := range monthTokens {
				tok = strings.TrimSpace(tok)
				m, err := strconv.Atoi(tok)
				if err != nil || m < 1 || m > 12 {
					return "", fmt.Errorf("bad month: %q", tok)
				}
				allowedMonths[m] = struct{}{}
			}
		}

		lastDayOfMonth := func(t time.Time) int {
			y, m, _ := t.Date()
			return time.Date(y, m+1, 0, 0, 0, 0, 0, t.Location()).Day()
		}

		date = date.AddDate(0, 0, 1)

		limit := 366 * 8
		for i := 0; i < limit; i++ {
			if !AfterNow(date, now) {
				date = date.AddDate(0, 0, 1)
				continue
			}

			month := int(date.Month())
			if len(parts) == 3 && !allowedMonths.In(month) {
				date = date.AddDate(0, 0, 1)
				continue
			}

			day := date.Day()
			ok := false

			if allowedDays.In(day) {
				ok = true
			} else if hasMinus1 || hasMinus2 {
				ld := lastDayOfMonth(date)
				if hasMinus1 && day == ld {
					ok = true
				} else if hasMinus2 && day == ld-1 {
					ok = true
				}
			}

			if ok {
				return date.Format(db.Layout), nil
			}

			date = date.AddDate(0, 0, 1)
		}

		return "", fmt.Errorf("cannot find next date for rule %q", repeat)
	}

	return date.Format(db.Layout), nil
}
