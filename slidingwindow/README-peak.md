## Peak requests in 60 seconds

`PeakRequestsInMinute` takes request timestamps sorted in ascending order,
in whole seconds. It returns the highest number of requests in any
60-second window. Requests exactly 60 seconds apart fall in separate windows.