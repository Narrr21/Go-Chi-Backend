package job

// Status represents the status of a job.
import "errors"

type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
)

var (
	ErrInvalidStatus     = errors.New("invalid status")
	ErrJobCannotRun      = errors.New("job cannot be run")
	ErrJobAlreadyRunning = errors.New("job is already running")
)

func (s Status) IsValid() bool {
	switch s {
	case StatusPending, StatusRunning, StatusDone, StatusFailed:
		return true
	default:
		return false
	}
}

// Job represents a job with an ID, payload, priority, and status.
type Job struct {
	ID, Payload string
	Priority    int
	Status      Status
}

func (j Job) CanRun() (bool, error) {
	if !j.Status.IsValid() {
		return false, ErrInvalidStatus
	}
	return j.Status == StatusPending, nil
}

func (j *Job) RunStart() error {
	if j.Status == StatusRunning {
		return ErrJobAlreadyRunning
	}
	if canRun, err := j.CanRun(); err != nil {
		return err
	} else if canRun {
		j.Status = StatusRunning
	}
	return nil
}
