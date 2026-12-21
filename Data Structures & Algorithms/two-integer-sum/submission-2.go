func twoSum(nums []int, target int) []int {
	visited := make(map[int]int, len(nums))

	for i, num := range nums {
		if j, ok := visited[target - num]; ok {
			return []int{j, i}
		}

		visited[num] = i
	}

	// Placeholder. The problem statement specifies that such numbers exist.
	return nil
}
