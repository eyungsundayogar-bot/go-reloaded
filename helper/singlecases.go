package helper

import "strings"

func applyCases(words []string) []string {
	for i := 0; i < len(words); i++ {
		if i > 0 {
			switch words[i] {
			case "(up)":
				words[i-1] = strings.ToUpper(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			case "(low)":
				words[i-1] = strings.ToLower(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			case "(cap)":
				words[i-1] = capitalize(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			}
		}
	}
	return words
}