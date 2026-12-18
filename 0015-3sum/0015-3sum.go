func threeSum(nums []int) [][]int {
	var list [][]int
	sort.Ints(nums)
	arrs := len(nums) - 1
	for i := range nums {
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		j, k := i+1, arrs
		for j < k {
			sum := nums[i] + nums[j] + nums[k]
			if sum > 0 {
				k--
				continue
			} else if sum < 0 {
				j++
				continue
			} else {
				list = append(list, []int{nums[i], nums[j], nums[k]})
				k--
				for j < k && nums[k] == nums[k+1] {
					k--
				}
			}
		}
	}
	return list
}