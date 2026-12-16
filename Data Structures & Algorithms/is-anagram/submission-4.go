func isAnagram(s string, t string) bool {
	if len(s) != len(t) { return false }

	letters := make(map[rune]int, len(s)/2)
	for _, letter := range s {
		letters[letter]++
	}

	for _, letter := range t {
		num, ok := letters[letter]
		if !ok || num <= 0 {
			return false
		}

		letters[letter]--
	}

	return true
}
