func findErrorNums(nums []int) []int {
	size := len(nums)
	missing, duplicate := 0, 0
    
	for i := 0; i < size; i++ {
		count := 0
		for j := 0; j < size; j++ {
			if nums[j] == i+1 {
				count++
			}
		}
		if count > 1 {
			duplicate = i + 1
		}
		if count == 0 {
			missing = i + 1
		}
	}
	return []int{duplicate, missing}
}
