func majorityElement(nums []int) []int {
	size := len(nums)
	hashmap := make(map[int]int, size)
	for _, val := range nums {
		hashmap[val]++
	}
	var result []int
	threshold := size / 3
	for key, value := range hashmap {
		if value > threshold {
			result = append(result, key)
		}
	}
	return result
}
