func maxProduct(nums []int) int {
	max1 := math.MinInt64
	max2 := math.MinInt64
	product := 1
	for _, val := range nums {
		product *= val
		if product > max1 {
			max1 = product
		}
		if product == 0 {
			product = 1
		}
	}
	product = 1
	for i := len(nums) - 1; i >= 0; i-- {
		product *= nums[i]
		if product > max2 {
			max2 = product
		}
		if product == 0 {
			product = 1
		}
	}
	if max1 > max2 {
		return max1
	} else {
		return max2
	}
}