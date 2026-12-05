package latency

import "container/heap"

type minHeap []int

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(value any) {
	*h = append(*h, value.(int))
}

func (h *minHeap) Pop() any {
	values := *h
	last := len(values) - 1
	value := values[last]
	*h = values[:last]
	return value
}

func SlowestThree(durations []int) []int {
	var top minHeap

	for _, ms := range durations {
		if len(top) < 3 {
			heap.Push(&top, ms)
		} else if ms > top[0] {
			top[0] = ms
			heap.Fix(&top, 0)
		}
	}

	result := make([]int, len(top))
	for i := len(result) - 1; i >= 0; i-- {
		result[i] = heap.Pop(&top).(int)
	}
	return result
}
