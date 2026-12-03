package models

type CopyStatus string

const (
	StatusQueued   CopyStatus = "queued"
	StatusRunning  CopyStatus = "running"
	StatusDone     CopyStatus = "done"
	StatusCanceled CopyStatus = "canceled"
	StatusError    CopyStatus = "error"
)

type CopyJob struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Status      CopyStatus `json:"status"`
	BytesCopied int64      `json:"bytes_copied"`
	TotalBytes  int64      `json:"total_bytes"`
	Error       string     `json:"error,omitempty"`
}

type QueueSnapshot struct {
	Jobs    []CopyJob `json:"jobs"`
	Current *CopyJob  `json:"current,omitempty"`
}

func (j CopyJob) Percent() float64 {
	if j.TotalBytes <= 0 {
		return 0
	}
	return float64(j.BytesCopied) / float64(j.TotalBytes) * 100
}

func (j CopyJob) Active() bool {
	return j.Status == StatusQueued || j.Status == StatusRunning
}
