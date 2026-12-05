package store

import (
	"taskflow/internal/job"
	"testing"
)

func TestMemory_SaveAndGet(t *testing.T) {
	store := NewMemory()
	sampleJob := job.Job{
		ID:       "job1",
		Payload:  "sample payload",
		Priority: 1,
		Status:   job.StatusPending,
	}
	err := store.Save(sampleJob)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	retrievedJob, err := store.Get("job1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if retrievedJob != sampleJob {
		t.Fatalf("Expected job %v, got %v", sampleJob, retrievedJob)
	}
}

func TestMemory_ReplaceExistingJob(t *testing.T) {
	store := NewMemory()
	sampleJob := job.Job{
		ID:       "job1",
		Payload:  "sample payload",
		Priority: 1,
		Status:   job.StatusPending,
	}
	err := store.Save(sampleJob)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	sampleJobUpdated := job.Job{
		ID:       "job1",
		Payload:  "updated payload",
		Priority: 2,
		Status:   job.StatusRunning,
	}
	err = store.Save(sampleJobUpdated)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	retrievedJob, err := store.Get("job1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if retrievedJob != sampleJobUpdated {
		t.Fatalf("Expected job %v, got %v", sampleJobUpdated, retrievedJob)
	}
}

func TestMemory_GetNonExistentJob(t *testing.T) {
	memoryStore := NewMemory()
	_, err := memoryStore.Get("nonexistent")
	if err == nil {
		t.Fatalf("Expected error for non-existent job, got nil")
	}
	if err != ErrJobNotFound {
		t.Fatalf("Expected ErrJobNotFound, got %v", err)
	}
}

func TestMemory_SaveJobWithInvalidID(t *testing.T) {
	memoryStore := NewMemory()
	invalidJob := job.Job{
		ID:       "",
		Payload:  "sample payload",
		Priority: 1,
		Status:   job.StatusPending,
	}
	err := memoryStore.Save(invalidJob)
	if err == nil {
		t.Fatalf("Expected error for job with empty ID, got nil")
	}
	if err != ErrSaveFailed {
		t.Fatalf("Expected ErrSaveFailed, got %v", err)
	}
}
