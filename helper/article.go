package helper

import "strings"

func fixArticle(words []string) []string {

	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" && strings.ContainsAny(words[i+1][:1], "aeiouhAEIOUH") {
			words[i] = "an"
		} else {
			if words[i] == "A" && strings.ContainsAny(words[i+1][:1], "aeiouhAEIOUH") {
				words[i] = "An"
			}
		}
	}
	return words
}