package concurrency

import "sync"

func CheckServices(services []string, check func(string) bool) []bool {
	results := make([]bool, len(services))
	var wg sync.WaitGroup

	for i, service := range services {
		wg.Add(1)

		go func(index int, name string) {
			defer wg.Done()
			results[index] = check(name)
		}(i, service)
	}

	wg.Wait()
	return results
}
