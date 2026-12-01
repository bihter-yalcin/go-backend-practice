package concurrency

import "testing"

func TestCountServerErrors(t *testing.T) {
	statuses := []int{200, 500, 404, 503}
	result := CountServerErrors(statuses)

	got := <-result
	if got != 2 {
		t.Fatalf("got %d server errors, want 2", got)
	}
}
