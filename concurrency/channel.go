package concurrency

func CountServerErrors(statuses []int) <-chan int {
	result := make(chan int, 1)

	go func() {
		count := 0
		for _, status := range statuses {
			if status >= 500 && status <= 599 {
				count++
			}
		}
		result <- count
	}()

	return result
}
