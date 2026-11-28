package queue

import "testing"

func TestJobDeque(t *testing.T) {
	var d JobDeque

	d.PushBack("job-1")
	d.PushBack("job-2")
	d.PushFront("urgent")

	if job, ok := d.PopFront(); !ok || job != "urgent" {
		t.Fatalf("PopFront: got (%q, %t), want urgent", job, ok)
	}

	if job, ok := d.PopBack(); !ok || job != "job-2" {
		t.Fatalf("PopBack: got (%q, %t), want job-2", job, ok)
	}

	if job, ok := d.PopFront(); !ok || job != "job-1" {
		t.Fatalf("PopFront: got (%q, %t), want job-1", job, ok)
	}

	if _, ok := d.PopFront(); ok {
		t.Fatal("PopFront should return false for an empty deque")
	}

	if _, ok := d.PopBack(); ok {
		t.Fatal("PopBack should return false for an empty deque")
	}
}
