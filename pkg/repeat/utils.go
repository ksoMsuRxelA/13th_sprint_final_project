package repeat

import "strconv"

type set map[string]struct{}

func (s set) In(key string) bool {
	if _, ok := s[key]; ok {
		return true
	}
	return false
}

const layout = "20060102"

const daysLimit = 400

var lettersSet = set{
	"y": struct{}{},
	"d": struct{}{},
	"w": struct{}{},
	"m": struct{}{},
}

var weekdaysSet set
var monthsSet set
var daysSet set
var weekdaysMap map[string]int

func init() {
	weekdaysSet, monthsSet, daysSet = make(set), make(set), make(set)
	weekdaysMap = make(map[string]int)

	for i := 1; i <= 7; i++ {
		weekdaysSet[strconv.Itoa(i)] = struct{}{}
	}

	for i := 1; i <= 12; i++ {
		monthsSet[strconv.Itoa(i)] = struct{}{}
	}

	for i := -2; i <= 31; i++ {
		if i == 0 {
			continue
		}
		daysSet[strconv.Itoa(i)] = struct{}{}
	}

	for i := 1; i <= 7; i++ {
		weekdaysMap[strconv.Itoa(i)] = i
	}
}
