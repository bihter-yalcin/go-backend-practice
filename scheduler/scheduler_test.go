package scheduler

import "testing"

func TestSchedulerReturnsEarliestJob(t *testing.T) {
	var s Scheduler
	s.Schedule(Job{Name: "report", RunAt: 30})
	s.Schedule(Job{Name: "email", RunAt: 10})
	s.Schedule(Job{Name: "cleanup", RunAt: 20})

	job, ok := s.Next()
	if !ok || job.Name != "email" {
		t.Fatalf("first job: got %q, ok=%t; want email", job.Name, ok)
	}

	s.Schedule(Job{Name: "retry", RunAt: 15})

	for _, want := range []string{"retry", "cleanup", "report"} {
		job, ok := s.Next()
		if !ok || job.Name != want {
			t.Fatalf("got %q, ok=%t; want %q", job.Name, ok, want)
		}
	}

	if _, ok := s.Next(); ok {
		t.Fatal("expected an empty scheduler")
	}
}
