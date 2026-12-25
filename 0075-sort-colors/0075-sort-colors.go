func sortColors(nums []int) {
	size := len(nums)
	count := make([]int, 3)
	for i := 0; i < size; i++ {
		count[nums[i]]++
	}
	n := 0
	i := 0
	for i < size && n < count[0] {
		nums[i] = 0
		i++
		n++
	}
	n = 0
	for i < size && n < count[1] {
		nums[i] = 1
		i++
		n++
	}
	n = 0
	for i < size && n < count[2] {
		nums[i] = 2
		i++
		n++
	}
}