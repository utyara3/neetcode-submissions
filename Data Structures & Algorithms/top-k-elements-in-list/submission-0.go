func topKFrequent(nums []int, k int) []int {
	counter := make(map[int]int, len(nums))
	for _, num := range nums { 
		counter[num]++ 
	}

	bucket := make([][]int, len(nums)+1)
	for num, freq := range counter {
		bucket[freq] = append(bucket[freq], num)
	}

	answer := make([]int, 0, k)
	index := len(bucket) - 1
	for k > 0 {
		for _, num := range bucket[index] {
			answer = append(answer, num)
			k--

			if k == 0 {
				break
			}
		}
		index--
	}

	return answer

}
