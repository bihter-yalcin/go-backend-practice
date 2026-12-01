# Concurrent health checks

`CheckServices` starts one goroutine per service. Each goroutine writes its
result at the service's original index. A `sync.WaitGroup` waits for all
checks to finish before the function returns.