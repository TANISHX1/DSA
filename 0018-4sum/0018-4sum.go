func fourSum(nums []int, target int) [][]int {
	sort.Ints(nums)
	var list [][]int
	nums_s := len(nums)
	for i := range nums {
		if i > 0 && nums[i] == nums[i-1] {
			i++
			continue
		}
		j := i + 1

		for j < nums_s {

			k, l := j+1, nums_s-1
			for k < l {
				sum := nums[i] + nums[j] + nums[k] + nums[l]

				if sum > target {
					l--
					continue
				}
				if sum < target {
					k++
					continue
				}
				if sum == target {
					list = append(list, []int{nums[i], nums[j], nums[k], nums[l]})
					l--
					for k < l && nums[l] == nums[l+1] {
						l--
					}
				}
			}
			for j+1 < nums_s && nums[j] == nums[j+1] {
				j++
				continue
			}
			j++
		}
	}
	return list
}
