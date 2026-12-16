func hasDuplicate(nums []int) bool {
    visited := make(map[int]struct{}, len(nums))

	for _, num := range nums {
		if _, ok := visited[num]; ok {
			return true
		} 
		
		visited[num] = struct{}{}
	}

	return false
}
