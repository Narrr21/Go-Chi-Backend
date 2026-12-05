package main

import (
	"bytes"
	"strings"
	"taskflow/internal/job"
	"taskflow/internal/store"
	"testing"
)

var _ JobStore = (*store.Memory)(nil)

func TestJobStore_Run(t *testing.T) {
	memStore := store.NewMemory()
	j := job.Job{
		ID:       "123",
		Payload:  "demo",
		Priority: 1,
		Status:   job.StatusPending,
	}

	var out bytes.Buffer
	err := memStore.Save(j)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if err := run(memStore, j.ID, &out); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !strings.Contains(out.String(), "Run dan save berhasil") {
		t.Fatalf("Expected output to contain %q, got %q", "Run san save berhasil", out.String())
	}

	retrievedJob, err := memStore.Get(j.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if retrievedJob.Status != job.StatusRunning {
		t.Fatalf("Expected job status to be running, got %v", retrievedJob.Status)
	}
}
