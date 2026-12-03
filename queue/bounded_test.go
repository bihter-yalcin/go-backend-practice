package queue

import "testing"

func TestBoundedQueue(t *testing.T) {
	q := NewBoundedQueue(2)

	if !q.Enqueue("job-1") || !q.Enqueue("job-2") {
		t.Fatal("expected room for the first two jobs")
	}
	if q.Enqueue("job-3") {
		t.Fatal("expected the full queue to reject job-3")
	}

	job, ok := q.Dequeue()
	if !ok || job != "job-1" {
		t.Fatalf("got %q, ok=%t, want job-1", job, ok)
	}

	if !q.Enqueue("job-3") {
		t.Fatal("expected room for job-3 after dequeue")
	}

	for _, want := range []string{"job-2", "job-3"} {
		job, ok := q.Dequeue()
		if !ok || job != want {
			t.Fatalf("got %q, ok=%t, want %q", job, ok, want)
		}
	}

	if _, ok := q.Dequeue(); ok {
		t.Fatal("expected the queue to be empty")
	}
}
