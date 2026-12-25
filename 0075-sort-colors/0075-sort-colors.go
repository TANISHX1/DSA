func sortColors(nums []int) {
	size := len(nums)
	count := make([]int, 3)
	for i := 0; i < size; i++ {
		count[nums[i]]++
	}
    fmt.Println(count)
	n := -1
	for i := 0; i < size;  {
		j := 0
		n++
		for i < size && j < count[n] {
			nums[i] = n
			i++
			j++
		}
	}
}
