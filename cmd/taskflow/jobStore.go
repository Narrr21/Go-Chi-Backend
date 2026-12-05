package main

import (
	"fmt"
	"io"
	"os"
	"taskflow/internal/job"
	"taskflow/internal/store"
)

type JobStore interface {
	Save(value job.Job) error
	Get(id string) (job.Job, error)
}

func run(jobstore JobStore, id string, out io.Writer) error {
	j, err := jobstore.Get(id)
	if err != nil {
		fmt.Fprintf(out, "Job tidak ditemukan, error: %v\n", err)
		return err
	}

	if canRun, err := j.CanRun(); err != nil {
		return err
	} else if canRun {
		if err := j.RunStart(); err != nil {
			fmt.Fprintf(out, "Run gagal, error: %v\n", err)
			return err
		} else {
			if err := jobstore.Save(j); err != nil {
				fmt.Fprintf(out, "Save gagal, error: %v\n", err)
				return err
			} else {
				fmt.Fprintln(out, "Run dan save berhasil")
			}
		}
	}
	return nil
}

func main() {
	memStore := store.NewMemory()
	j := job.Job{
		ID:       "123",
		Payload:  "demo",
		Priority: 1,
		Status:   job.StatusPending,
	}

	if err := memStore.Save(j); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := run(memStore, j.ID, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
