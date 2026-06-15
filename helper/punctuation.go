package helper

import (
	"regexp"
	"strings"
)

func fixPunctuation(words []string) []string {
	word := strings.Join(words, " ")
	punc := regexp.MustCompile(`\s*([,.;:!?]+)`)
	word = punc.ReplaceAllString(word, "$1")
	punc2 := regexp.MustCompile(`([,.;:!?]+)(\s*)(\w)`)
	word = punc2.ReplaceAllString(word, "$1 $3")
	return []string{word}
}
