
func searchMatrix(matrix [][]int, target int) bool {
	m := len(matrix)
	n := len(matrix[0])

	low, high := 0, m-1
	for low <= high {
		mid := low + (high-low)/2
		if matrix[mid][0] < target && matrix[mid][n-1] > target {
			break
		}
		if matrix[mid][0] > target {
			high = mid - 1
			continue
		} else {
			low = mid + 1
		}
	}
	row := (low + high) / 2
	low, high = 0, n-1

	for low <= high {
		mid := low + (high-low)/2
		if matrix[row][mid] == target {
			return true
		}
		if matrix[row][mid] > target {
			high = mid - 1
			continue
		} else {
			low = mid + 1
		}
	}
	return false
}