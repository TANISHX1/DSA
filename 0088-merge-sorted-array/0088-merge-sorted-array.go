func merge(nums1 []int, m int, nums2 []int, n int) {

	l, r := m-1, m+n-1
	n = n - 1

	for n >= 0 {
		if l >= 0 && nums1[l] > nums2[n] {
			nums1[r] = nums1[l]
			l--
		}else {
			nums1[r] = nums2[n]
			n--
		}
		r--
	}
}
