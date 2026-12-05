## Worker pool

Three workers read service indexes from a shared channel. Each worker
checks one service at a time and writes the result at its original index.
The function waits for all workers to finish before returning.