package scheduler

import "testing"

func TestPriorityQueue(t *testing.T) {
	var q PriorityQueue
	q.Enqueue(PriorityJob{Name: "report", Priority: 1})
	q.Enqueue(PriorityJob{Name: "email", Priority: 3})

	job, ok := q.Next()
	if !ok || job.Name != "email" {
		t.Fatalf("first job: got %q, ok=%t, want email", job.Name, ok)
	}

	q.Enqueue(PriorityJob{Name: "payment-retry", Priority: 5})

	for _, want := range []string{"payment-retry", "report"} {
		job, ok := q.Next()
		if !ok || job.Name != want {
			t.Fatalf("got %q, ok=%t, want %q", job.Name, ok, want)
		}
	}

	if _, ok := q.Next(); ok {
		t.Fatal("expected an empty queue")
	}
}
