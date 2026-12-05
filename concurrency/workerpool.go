package concurrency

import "sync"

func CheckServicesWithPool(services []string, check func(string) bool) []bool {
	const workerCount = 3

	jobs := make(chan int)
	results := make([]bool, len(services))
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for index := range jobs {
				results[index] = check(services[index])
			}
		}()
	}

	for index := range services {
		jobs <- index
	}
	close(jobs)

	wg.Wait()
	return results
}
