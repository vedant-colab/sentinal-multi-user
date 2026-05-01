package metrics

import "sync/atomic"

var (
	TotalJobs   int64
	SuccessJobs int64
	FailedJobs  int64
)

func IncTotal() {
	atomic.AddInt64(&TotalJobs, 1)
}

func IncSuccess() {
	atomic.AddInt64(&SuccessJobs, 1)
}

func IncFailed() {
	atomic.AddInt64(&FailedJobs, 1)
}

func Snapshot() (total, success, failed int64) {
	return atomic.LoadInt64(&TotalJobs),
		atomic.LoadInt64(&SuccessJobs),
		atomic.LoadInt64(&FailedJobs)
}
