## Double-ended job queue

`JobDeque` uses a doubly linked list. Use `PushBack` for a regular job
and `PushFront` for an urgent job. `PopFront` and `PopBack` remove a job
from either end. All four operations take O(1) time.

Run `go test -v ./queue` from the repository root.