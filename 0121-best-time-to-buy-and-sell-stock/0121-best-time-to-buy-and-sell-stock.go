func maxProfit(prices []int) int {
	maxpft, pft := 0, 0
	minval := prices[0]
	for i := 1; i < len(prices); i++ {
		pft = prices[i] - minval
		if pft > maxpft {
			maxpft = pft
		}
		minval = MIN(minval, prices[i])
	}
return maxpft
}

func MIN(val1, val2 int) int {
	if val1 <= val2 {
		return val1
	}
	return val2
}
