# Counting unique users

Each user ID becomes a key in a Go map. Repeated requests from the same
user reuse the same key. The number of keys is the number of unique users.

Run `go test -v ./usermap` from the repository root.