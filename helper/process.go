package helper

import "strings"

func Process(input string) string {
	words := strings.Fields(input)
	words = convertBase(words)
	words = applyCases(words)
	words = multiCases(words)
	words = fixArticle(words)
	words = fixPunctuation(words)
	words = fixQuotes(words)
	return strings.Join(words, " ")
}