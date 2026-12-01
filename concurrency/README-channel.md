## Receiving a result through a channel

`CountServerErrors` starts one goroutine to count HTTP 5xx responses.
It sends one integer through a buffered channel. The caller reads the
count with `got := <-result`.