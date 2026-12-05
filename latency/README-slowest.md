# Three slowest requests

`SlowestThree` keeps the three highest response times in a min-heap.
It returns them from slowest to fastest. If there are fewer than three
requests, it returns all available durations.

Run `go test -v ./latency` from the repository root.