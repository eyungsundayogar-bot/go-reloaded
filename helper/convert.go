package helper

import "strconv"

func convert(s string, base int) string {
	val, err := strconv.ParseInt(s, base, 64)
	if err != nil {
		return ""
	}
	return strconv.FormatInt(val, 10)
}