func generate(numRows int) [][]int {
	var list [][]int
	for i := 0; i < numRows; i++ {
		temp := []int{1}
		for j := 0; j < i; j++ {
			temp = append(temp,temp[j] * (i - j))
			temp[j+1] = temp[j+1] / (j + 1)
		}
		list = append(list, temp)
	}
	return list
}
