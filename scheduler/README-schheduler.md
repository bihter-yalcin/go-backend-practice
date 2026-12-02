# Scheduled jobs with a min-heap

`Schedule` adds a job. `Next` removes the job with the earliest `RunAt`
value, or returns `false` when the scheduler is empty. Adding and removing
a job each take O(log n) time.

Run `go test -v ./scheduler` from the repository root.