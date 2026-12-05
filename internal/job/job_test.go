package job

import "testing"

func TestStatusIsValid(t *testing.T) {
	tests := []struct {
		status   Status
		expected bool
	}{
		{StatusPending, true},
		{StatusRunning, true},
		{StatusDone, true},
		{StatusFailed, true},
		{"invalid", false},
	}

	for _, test := range tests {
		result := test.status.IsValid()
		if result != test.expected {
			t.Errorf("Expected %v for status %v, got %v", test.expected, test.status, result)
		}
	}
}

func TestJobCanRun(t *testing.T) {
	tests := []struct {
		job      Job
		expected bool
	}{
		{Job{Status: StatusPending}, true},
		{Job{Status: StatusRunning}, false},
		{Job{Status: StatusDone}, false},
		{Job{Status: StatusFailed}, false},
		{Job{Status: "invalid"}, false},
	}

	for _, test := range tests {
		result, err := test.job.CanRun()
		if err != nil {
			if test.job.Status == "invalid" {
				if err != ErrInvalidStatus {
					t.Errorf("Unexpected error for job with status invalid: %v", err)
				}
			} else {
				t.Errorf("Unexpected error for job with status %v: %v", test.job.Status, err)
			}
			continue
		}
		if result != test.expected {
			t.Errorf("Expected %v for job with status %v, got %v", test.expected, test.job.Status, result)
		}
	}
}

func TestJobRunStart(t *testing.T) {
	tests := []struct {
		job      Job
		expected bool
	}{
		{Job{Status: StatusPending}, true},
		{Job{Status: StatusRunning}, false},
		{Job{Status: StatusDone}, false},
		{Job{Status: StatusFailed}, false},
		{Job{Status: "invalid"}, false},
	}

	for _, test := range tests {
		beforeStatus := test.job.Status
		err := test.job.RunStart()
		if test.expected {
			if err != nil {
				t.Errorf("Expected no error for job with status %v, got %v", test.job.Status, err)
			}
			if test.job.Status != StatusRunning {
				t.Errorf("Expected job status to be %v after RunStart, got %v", StatusRunning, test.job.Status)
			}
		} else {
			if beforeStatus == StatusRunning && err != ErrJobAlreadyRunning {
				t.Errorf("Expected ErrJobAlreadyRunning for job with status %v, got %v", beforeStatus, err)
			} else if beforeStatus == "invalid" && err != ErrInvalidStatus {
				t.Errorf("Expected ErrInvalidStatus for job with status invalid, got %v", err)
			} else if beforeStatus != StatusRunning && beforeStatus != "invalid" && err != nil {
				t.Errorf("Expected no error for job with status %v, got %v", beforeStatus, err)
			}
		}
	}
}
