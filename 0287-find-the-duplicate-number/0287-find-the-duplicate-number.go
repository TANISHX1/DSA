func findDuplicate(nums []int) int {
    sort.Ints(nums)
duplicate:=0
	for i:=1;i<len(nums);i++{
		if nums[i-1] == nums[i]{
		duplicate = nums[i]
			break
		}
	}
	return duplicate
}