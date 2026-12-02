package scheduler

import "container/heap"

type Job struct {
	Name  string
	RunAt int
}

type jobHeap []Job

func (h jobHeap) Len() int           { return len(h) }
func (h jobHeap) Less(i, j int) bool { return h[i].RunAt < h[j].RunAt }
func (h jobHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *jobHeap) Push(value any) {
	*h = append(*h, value.(Job))
}

func (h *jobHeap) Pop() any {
	jobs := *h
	last := len(jobs) - 1
	job := jobs[last]
	jobs[last] = Job{}
	*h = jobs[:last]
	return job
}

type Scheduler struct {
	jobs jobHeap
}

func (s *Scheduler) Schedule(job Job) {
	heap.Push(&s.jobs, job)
}

func (s *Scheduler) Next() (Job, bool) {
	if len(s.jobs) == 0 {
		return Job{}, false
	}

	return heap.Pop(&s.jobs).(Job), true
}
