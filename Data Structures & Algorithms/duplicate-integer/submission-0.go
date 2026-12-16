func hasDuplicate(nums []int) bool {
    visited := make(map[int]struct{}, len(nums))

	for _, num := range nums {
		if _, ok := visited[num]; !ok {
			visited[num] = struct{}{}
		} else {
			return true
		}
	}

	return false
}
