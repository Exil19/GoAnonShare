package utils

import "strconv"

func StrToInt(param string) int {
	value, err := strconv.Atoi(param)
	if err != nil {
		return 24
	}
	return value
}
