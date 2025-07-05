package util

import (
	"strconv"
	"strings"
	"time"
)

func (pkg *Util) StringToInt64(str string) int64 {
	v, _ := strconv.ParseInt(str, 10, 64)
	return int64(v)
}

func (pkg *Util) StringToInt(str string) int {
	v, _ := strconv.Atoi(str)
	return int(v)
}

func (pkg *Util) StringToFloat64(str string) float64 {
	v, _ := strconv.ParseFloat(str, 64)
	return float64(v)
}

func (pkg *Util) IntToString(num int) string {
	v := strconv.Itoa(num)
	return v
}

func (pkg *Util) Int64ToString(num int64) string {
	return strconv.Itoa(int(num))
}

func (pkg *Util) StringToArrayString(str string, delimiter string) []string {
	return strings.Split(str, delimiter)
}

func (pkg *Util) StringToArrayInt(str string, delimiter string) []int {
	var arrInt []int
	arrStr := strings.Split(str, delimiter)
	for _, s := range arrStr {
		if s != "" {
			v, _ := strconv.Atoi(s)
			arrInt = append(arrInt, v)
		}
	}
	return arrInt
}

func (pkg *Util) StringToArrayInt64(str string, delimiter string) []int64 {
	var arrInt64 []int64
	arrStr := strings.Split(str, delimiter)
	for _, s := range arrStr {
		if s != "" {
			v, _ := strconv.ParseInt(s, 10, 64)
			arrInt64 = append(arrInt64, v)
		}
	}
	return arrInt64
}

func (pkg *Util) TimeToString(dt time.Time) string {
	return dt.Format(time.RFC3339)
}

func (pkg *Util) StringToTime(str string) time.Time {
	dt, err := time.Parse(time.RFC3339, str)
	if err != nil {
		pkg.log.Logrus.Errorln("failed convert string to time, ", str)
	}
	return dt
}

func (pkg *Util) ArrayStringToString(arr []string, delimiter string) string {
	var s string
	for i, v := range arr {
		if i > 0 {
			s += delimiter
		}
		s += v
	}
	return s
}

func (pkg *Util) ArrayIntToString(arr []int, delimiter string) string {
	var s string
	for i, v := range arr {
		if i > 0 {
			s += delimiter
		}
		s += strconv.Itoa(int(v))
	}
	return s
}

func (pkg *Util) ArrayInt64ToString(arr []int64, delimiter string) string {
	var s string
	for i, v := range arr {
		if i > 0 {
			s += delimiter
		}
		s += strconv.Itoa(int(v))
	}
	return s
}

func (pkg *Util) ArrayStringToArrayInt(arrStr []string) []int {
	var arrInt []int
	for _, s := range arrStr {
		if s != "" {
			v, _ := strconv.Atoi(s)
			arrInt = append(arrInt, v)
		}
	}
	return arrInt
}

func (pkg *Util) ArrayStringToArrayInt64(arrStr []string) []int64 {
	var arrInt64 []int64
	for _, s := range arrStr {
		if s != "" {
			v, _ := strconv.ParseInt(s, 10, 64)
			arrInt64 = append(arrInt64, v)
		}
	}
	return arrInt64
}

func (pkg *Util) IntToRoman(number int) string {
	maxRomanNumber := 3999
	if number > maxRomanNumber {
		return strconv.Itoa(number)
	}

	conversions := []struct {
		value int
		digit string
	}{
		{1000, "M"},
		{900, "CM"},
		{500, "D"},
		{400, "CD"},
		{100, "C"},
		{90, "XC"},
		{50, "L"},
		{40, "XL"},
		{10, "X"},
		{9, "IX"},
		{5, "V"},
		{4, "IV"},
		{1, "I"},
	}

	var roman strings.Builder
	for _, conversion := range conversions {
		for number >= conversion.value {
			roman.WriteString(conversion.digit)
			number -= conversion.value
		}
	}

	return roman.String()
}

func (pkg *Util) JoinInt64(nums []int64, sep string) string {
	stringNums := make([]string, len(nums))
	for i, num := range nums {
		stringNums[i] = strconv.FormatInt(num, 10)
	}

	return strings.Join(stringNums, sep)
}
