
func longestConsecutive(nums []int) int {

	hashmap := make(map[int]bool,  len(nums))

	for _, val := range nums {
		hashmap[val] = true
	}
	max := 0

	for key, _ := range hashmap {
		if !hashmap[key-1] {
			currentnum := key
			for hashmap[currentnum+1] {
				currentnum++
			}
			max = max_val(max, (currentnum - key + 1))
		}
	}
	return max
}

func max_val(val1, val2 int) int {
	if val1 > val2 {
		return val1
	}
	return val2
}
