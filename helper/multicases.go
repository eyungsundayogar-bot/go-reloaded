package helper

import "strings"

func multiCases(words []string) []string {
	for i := 0; i < len(words); i++ {
		if i+1 < len(words) && strings.HasPrefix(words[i], "(") && strings.HasSuffix(words[i+1], ")") {
			cmd := words[i]
			numStr := words[i+1]
			num := numStr[:len(numStr)-1]
			n, err := rawNum(num)
			if err != nil {
				continue
			}
			start := i - n
			if start < 0 {
				start = 0
			}
			for j := start; j < i; j++ {
				switch cmd {
				case "(up,":
					words[j] = strings.ToUpper(words[j])
				case "(low,":
					words[j] = strings.ToLower(words[j])
				case "(cap,":
					words[j] = capitalize(words[j])
				}
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
	}
	return words
}
