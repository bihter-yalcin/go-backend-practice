package queue

type BoundedQueue struct {
	queue    JobQueue
	capacity int
}

func NewBoundedQueue(capacity int) *BoundedQueue {
	if capacity < 0 {
		panic("queue capacity cannot be negative")
	}
	return &BoundedQueue{capacity: capacity}
}

func (q *BoundedQueue) Enqueue(job string) bool {
	if len(q.queue.jobs) >= q.capacity {
		return false
	}

	q.queue.Enqueue(job)
	return true
}

func (q *BoundedQueue) Dequeue() (string, bool) {
	return q.queue.Dequeue()
}
