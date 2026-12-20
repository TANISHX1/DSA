func findMaxConsecutiveOnes(nums []int) int {
	count := 0
	maxcount := 0
	for i := 0; i < len(nums); i++ {
		if nums[i] == 1 {
			for i < len(nums) && nums[i] == 1 {
				count++
				i++
			}
			if count > maxcount {
				maxcount = count
			}
		}
		count = 0
	}
	return maxcount
}
