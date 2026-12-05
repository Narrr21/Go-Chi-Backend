package store

import (
	"errors"
	"taskflow/internal/job"
)

var (
	ErrJobNotFound = errors.New("job not found")
	ErrSaveFailed  = errors.New("failed to save job")
)

type Memory struct {
	jobs map[string]job.Job
}

func NewMemory() *Memory {
	return &Memory{
		jobs: make(map[string]job.Job),
	}
}

func (m *Memory) Save(value job.Job) error {
	if value.ID == "" {
		return ErrSaveFailed
	}
	m.jobs[value.ID] = value
	return nil
}

func (m *Memory) Get(id string) (job.Job, error) {
	if job, exists := m.jobs[id]; exists {
		return job, nil
	}
	return job.Job{}, ErrJobNotFound
}
