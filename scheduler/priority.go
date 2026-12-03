package scheduler

import "container/heap"

type PriorityJob struct {
	Name     string
	Priority int
}

type priorityHeap []PriorityJob

func (h priorityHeap) Len() int           { return len(h) }
func (h priorityHeap) Less(i, j int) bool { return h[i].Priority > h[j].Priority }
func (h priorityHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *priorityHeap) Push(value any) {
	*h = append(*h, value.(PriorityJob))
}

func (h *priorityHeap) Pop() any {
	jobs := *h
	last := len(jobs) - 1
	job := jobs[last]
	jobs[last] = PriorityJob{}
	*h = jobs[:last]
	return job
}

type PriorityQueue struct {
	jobs priorityHeap
}

func (q *PriorityQueue) Enqueue(job PriorityJob) {
	heap.Push(&q.jobs, job)
}

func (q *PriorityQueue) Next() (PriorityJob, bool) {
	if len(q.jobs) == 0 {
		return PriorityJob{}, false
	}

	return heap.Pop(&q.jobs).(PriorityJob), true
}
