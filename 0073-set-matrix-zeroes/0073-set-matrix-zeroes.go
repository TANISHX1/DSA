func setZeroes(matrix [][]int) {
	m := len(matrix)
	n := len(matrix[0])
	var zero [][]int
	for i := 0; i < m; i++ {

		for j := 0; j < n; j++ {
			if matrix[i][j] == 0 {
				zero = append(zero, []int{i, j})
			}
		}
	}
	for _, val := range zero {
		row, col := val[0], val[1]
		for k := 0; k < n; k++ {
			matrix[row][k] = 0
		}
		for k := 0; k < m; k++ {
			matrix[k][col] = 0
		}
	}
}
