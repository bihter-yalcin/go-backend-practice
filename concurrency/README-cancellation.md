## Context cancellation

`WaitForJob` waits for a job or a cancellation signal. Calling `cancel()`
lets the worker stop waiting even when the job channel is open and empty.
A closed job channel signals normal completion.