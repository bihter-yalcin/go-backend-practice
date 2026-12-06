package concurrency

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWaitForJobStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jobs := make(chan string)
	result := make(chan error, 1)

	go func() {
		_, err := WaitForJob(ctx, jobs)
		result <- err
	}()

	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("worker did not stop after cancellation")
	}
}

func TestWaitForJobReceivesJob(t *testing.T) {
	jobs := make(chan string, 1)
	jobs <- "job-1"

	job, err := WaitForJob(context.Background(), jobs)
	if err != nil || job != "job-1" {
		t.Fatalf("got (%q, %v), want job-1 and nil", job, err)
	}
}

func TestWaitForJobHandlesClosedQueue(t *testing.T) {
	jobs := make(chan string)
	close(jobs)

	job, err := WaitForJob(context.Background(), jobs)
	if err != nil || job != "" {
		t.Fatalf("got (%q, %v), want empty job and nil", job, err)
	}
}
