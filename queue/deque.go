package queue

import "container/list"

type JobDeque struct {
	jobs list.List
}

func (d *JobDeque) PushFront(job string) {
	d.jobs.PushFront(job)
}

func (d *JobDeque) PushBack(job string) {
	d.jobs.PushBack(job)
}

func (d *JobDeque) PopFront() (string, bool) {
	return d.remove(d.jobs.Front())
}

func (d *JobDeque) PopBack() (string, bool) {
	return d.remove(d.jobs.Back())
}

func (d *JobDeque) remove(element *list.Element) (string, bool) {
	if element == nil {
		return "", false
	}

	job := d.jobs.Remove(element).(string)
	return job, true
}
