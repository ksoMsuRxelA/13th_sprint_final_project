package nextdate

import "strconv"

type setInt map[int]struct{}

func (s setInt) In(key int) bool {
	if _, ok := s[key]; ok {
		return true
	}
	return false
}

type setStr map[string]struct{}

func (s setStr) In(key string) bool {
	if _, ok := s[key]; ok {
		return true
	}
	return false
}

const Layout = "20060102"

const daysLimit = 400

var lettersSet = setStr{
	"y": struct{}{},
	"d": struct{}{},
	"w": struct{}{},
	"m": struct{}{},
}

var weekdaysSet setStr
var monthsSet setInt
var daysSet setInt
var weekdaysMap map[string]int

func init() {
	weekdaysSet, monthsSet, daysSet = make(setStr), make(setInt), make(setInt)
	weekdaysMap = make(map[string]int)

	for i := 1; i <= 7; i++ {
		weekdaysSet[strconv.Itoa(i)] = struct{}{}
	}

	for i := 1; i <= 12; i++ {
		monthsSet[i] = struct{}{}
	}

	for i := -2; i <= 31; i++ {
		if i == 0 {
			continue
		}
		daysSet[i] = struct{}{}
	}

	for i := 1; i <= 7; i++ {
		weekdaysMap[strconv.Itoa(i)] = i
	}
}
