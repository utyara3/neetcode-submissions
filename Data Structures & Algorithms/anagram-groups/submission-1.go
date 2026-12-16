func getFreqArray(str string) [26]uint16 {
	var freqArr [26]uint16

	for i := 0; i < len(str); i++ {
		freqArr[str[i]-'a']++
	}

	return freqArr
}

func groupAnagrams(strs []string) [][]string {
	groups := make(map[[26]uint16][]string)

	for _, str := range strs {
		freqArr := getFreqArray(str)
		groups[freqArr] = append(groups[freqArr], str)
	}

	retGroups := make([][]string, 0, len(groups))
	for _, group := range groups {
		retGroups = append(retGroups, group)
	}

	return retGroups
}