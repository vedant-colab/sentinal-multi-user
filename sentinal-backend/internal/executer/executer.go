package executor

import "sentinal-backend/internal/models"

type Result struct {
	Stdout string
	Stderr string
}

type Executor interface {
	Execute(job models.Job) (Result, error)
}
