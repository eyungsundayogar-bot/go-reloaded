package helper

func convertBase(words []string) []string {
	for i := 0; i < len(words); i++ {
		if i > 0 {
			switch words[i] {
			case "(hex)":
				words[i-1] = convert(words[i-1], 16)
				words = append(words[:i], words[i+1:]...)
				i--
			case "(bin)":
				words[i-1] = convert(words[i-1], 2)
				words = append(words[:i], words[i+1:]...)
				i--
			}
		}
	}
	return words
}