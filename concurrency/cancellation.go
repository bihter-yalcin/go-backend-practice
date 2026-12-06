package concurrency

import "context"

func WaitForJob(ctx context.Context, jobs <-chan string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case job, ok := <-jobs:
		if !ok {
			return "", nil
		}
		return job, nil
	}
}
