## Bounded FIFO queue

`BoundedQueue` limits how many jobs can wait in the queue. `Enqueue`
returns false when the queue is full. Removing the oldest job frees
one slot for a new job.