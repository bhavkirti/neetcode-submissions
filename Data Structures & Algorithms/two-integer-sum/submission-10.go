func twoSum(nums []int, target int) []int {
    hm := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		req := target - nums[i]
		if j, found := hm[req]; found{
			if i < j {
				return []int{i, j}
			}
			return []int{j, i}
		}
		hm[nums[i]] = i
	}
	return []int{-1,-1}
}
