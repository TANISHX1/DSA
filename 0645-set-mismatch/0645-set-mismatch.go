func findErrorNums(nums []int) []int {
	size := len(nums)
	temp := make([]int, size+1)
	duplicate, missing := 0, 0
	for i := 0; i < size; i++ {
		temp[nums[i]]++
	}

	for i := 1; i < size+1; i++ {
		if temp[i] > 1 {
			duplicate = i
		}
		if temp[i] == 0 {
			missing = i
		}
	}

	return []int{duplicate, missing}
}
