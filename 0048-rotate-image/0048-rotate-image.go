func rotate(matrix [][]int) {
	size := len(matrix)
	for i := 0; i < size-1; i++ {
		for j := i + 1; j < size; j++ {
			temp := matrix[i][j]
			matrix[i][j] = matrix[j][i]
			matrix[j][i] = temp
		}
	}

	for i := 0; i < size; i++ {
		l, r := 0, size-1
		for l<r{
			temp:= matrix[i][l]
			matrix[i][l] = matrix[i][r]
			matrix[i][r] =temp
			l++
			r--
		}
	}
}
