package helper

import (
	"strings"
	"unicode"
)

func capitalize(s string) string {
	s = strings.ToLower(s)
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}