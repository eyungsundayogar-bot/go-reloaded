package helper

import (
	"regexp"
	"strings"
)

func fixQuotes(words []string) []string {
	word := strings.Join(words, " ")
	word = regexp.MustCompile(`'\s+(.*?)\s+'`).ReplaceAllString(word, "'$1'")
	return []string{word}
}