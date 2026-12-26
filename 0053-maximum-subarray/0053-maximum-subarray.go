func maxSubArray(nums []int) int {
	max := math.MinInt64
	sum := 0
	for _, val := range nums {
		sum += val
		if sum > max {
			max = sum
		}
		if sum < 0 {
			sum = 0
		}
	}
    return max
}
