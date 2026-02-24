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
	raw := strings.TrimSpace(rule)

	parts := strings.Split(raw, " ")
	if !lettersSet.In(parts[0]) {
		return fmt.Errorf("invalid rule: wrong letter. got: %q\n", parts[0])
	}

	switch data := strings.Join(parts[1:], " "); {
	case parts[0] == "y":
		if len(parts) > 1 {
			return fmt.Errorf("invalid rule: excessive data after \"y\". got: %q\n", data)
		}
	case parts[0] == "d":
		if len(parts) != 2 {
			return fmt.Errorf("invalid rule: exсessive or insufficient data after \"d\". got: %q\n", data)
		}

		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("invalid rule: something went wrong during converting number of days. got: %q\n", parts[1])
		}

		if days <= 0 || days > daysLimit {
			return fmt.Errorf("invalid rule: unsupported number of days. got: %q\n", parts[1])
		}
	case parts[0] == "w":
		if len(parts) != 2 {
			return fmt.Errorf("invalid rule: exсessive or insufficient data after \"w\". got: %q\n", data)
		}

		wdaysStr := strings.Split(parts[1], ",")

		for _, wdayStr := range wdaysStr {
			if !weekdaysSet.In(wdayStr) {
				return fmt.Errorf("invalid rule: unsupported weekday number. got: %q\n", wdayStr)
			}

			if count := strings.Count(parts[1], wdayStr); count > 1 { // cuz single digit values
				return fmt.Errorf("invalid rule: duplicated weekday spotted. got: %q\n", parts[1])
			}
		}
	case parts[0] == "m":
		if len(parts) < 2 || len(parts) > 3 {
			return fmt.Errorf("invalid rule: exсessive or insufficient data after \"m\". got: %q\n", data)
		}

		daysStr := strings.Split(parts[1], ",")

		seenDays := make(set, len(daysStr))
		for _, dayStr := range daysStr {
			if !daysSet.In(dayStr) {
				return fmt.Errorf("invalid rule: unsupported day number. got: %q\n", dayStr)
			}

			if seenDays.In(dayStr) {
				return fmt.Errorf("invalid rule: duplicated day spotted. got: %q\n", parts[1])
			}
			seenDays[dayStr] = struct{}{}
		}

		if len(parts) == 3 {
			monthsStr := strings.Split(parts[2], ",")
			seenMonths := make(set, len(monthsStr))

			for _, monthStr := range monthsStr {
				if !monthsSet.In(monthStr) {
					return fmt.Errorf("invalid rule: unsupported month number. got: %q\n", monthStr)
				}

				if seenMonths.In(monthStr) {
					return fmt.Errorf("invalid rule: duplicated month spotted. got: %q\n", parts[2])
				}
				seenMonths[monthStr] = struct{}{}
			}
		}
	}

	return nil
}

func NextDate(now time.Time, dstart, repeat string) (string, error) {

}
