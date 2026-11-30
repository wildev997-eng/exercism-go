package binarysearch

func SearchInts(list []int, key int) int {
	left := 0
	right := len(list) - 1

	for left <= right {
		middle := left + (right-left)/2

		if list[middle] == key {
			return middle
		}

		if list[middle] > key {
			right = middle - 1
		} else {
			left = middle + 1
		}
	}

	return -1
}
