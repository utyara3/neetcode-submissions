func getFreqArray(str string) [26]int {
	var freqArr [26]int

	for _, letter := range str {
		freqArr[letter-'a']++
	}

	return freqArr
}

func groupAnagrams(strs []string) [][]string {
	groups := make(map[[26]int][]string)

	for _, str := range strs {
		freqArr := getFreqArray(str)

		group, ok := groups[freqArr]
		if !ok {
			groups[freqArr] = []string{str}
			continue
		}

		groups[freqArr] = append(group, str)
	}

	retGroups := make([][]string, 0, len(groups))
	for _, group := range groups {
		retGroups = append(retGroups, group)
	}

	return retGroups
}
