package slidingwindow

func PeakRequestsInMinute(seconds []int) int {
	left := 0
	peak := 0

	for right, now := range seconds {
		for now-seconds[left] >= 60 {
			left++
		}

		count := right - left + 1
		if count > peak {
			peak = count
		}
	}

	return peak
}
