func twoSum(nums []int, target int) []int {
	visited := make(map[int]int)

	for i, num := range nums {
		missingNumber := target - num
		numInd, ok := visited[missingNumber]
		if ok {
			return []int{numInd, i}
		}

		visited[num] = i
	}

	// Placeholder. The problem statement specifies that such numbers exist.
	return []int{}
}
